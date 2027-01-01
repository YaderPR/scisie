package authz

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"scisie/backend/internal/platform/rauthy"
)

const (
	rauthyCompensationTimeout = 5 * time.Second
	avatarCleanupTimeout      = 5 * time.Second
)

// ErrInvalidIdentity indica que el token autenticado no trae un sub/correo
// utilizables para sincronizar el espejo local.
var ErrInvalidIdentity = errors.New("el token no contiene una identidad válida")

// RauthyAdmin es el subconjunto de la Admin API de Rauthy que usa el servicio.
type RauthyAdmin interface {
	CreateUser(ctx context.Context, input rauthy.NewUserInput) (*rauthy.User, error)
	PatchUser(ctx context.Context, id string, put []rauthy.PatchValue, del []string) (*rauthy.User, error)
	DeleteUser(ctx context.Context, id string) error
}

// avatarRepository es el subconjunto del repositorio que usa la lógica de
// avatares; permite probar el servicio con un doble sin PostgreSQL.
type avatarRepository interface {
	userExists(ctx context.Context, sub string) (bool, error)
	replaceAvatar(ctx context.Context, sub, objectKey, mime string, size int, sha256Hex string) (*Avatar, string, error)
	getAvatar(ctx context.Context, sub string) (*Avatar, string, error)
}

// Service implementa las reglas de negocio de usuarios, roles y permisos.
// Coordina PostgreSQL (fuente de verdad de roles/permisos y espejo local) con
// la Admin API de Rauthy (identidad, credenciales y estado habilitado) y con
// MinIO para los binarios de los avatares.
type Service struct {
	pool              *pgxpool.Pool
	repo              *repository
	avatarRepo        avatarRepository
	avatarStore       AvatarStorage
	rauthy            RauthyAdmin
	initialAdminEmail string
	logger            *slog.Logger
}

// NewService construye el servicio de autorización.
func NewService(pool *pgxpool.Pool, rauthyAdmin RauthyAdmin, avatarStore AvatarStorage, initialAdminEmail string, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	repo := newRepository(pool)
	return &Service{
		pool:              pool,
		repo:              repo,
		avatarRepo:        repo,
		avatarStore:       avatarStore,
		rauthy:            rauthyAdmin,
		initialAdminEmail: strings.ToLower(strings.TrimSpace(initialAdminEmail)),
		logger:            logger,
	}
}

// Authenticate sincroniza el usuario autenticado desde los claims del JWT y
// devuelve su identidad local con roles y permisos efectivos.
func (s *Service) Authenticate(ctx context.Context, sub, email string) (*Identity, error) {
	// El identificador de Rauthy distingue mayúsculas y minúsculas.
	sub = strings.TrimSpace(sub)
	if !isRauthyID(sub) {
		return nil, ErrInvalidIdentity
	}
	normalizedEmail, err := normalizeEmail(email)
	if err != nil {
		return nil, ErrInvalidIdentity
	}
	nombre := "Usuario"
	if at := strings.Index(normalizedEmail, "@"); at > 0 {
		nombre = normalizedEmail[:at]
	}
	identity, err := s.repo.ensureUser(ctx, sub, normalizedEmail, nombre, s.initialAdminEmail)
	if err != nil {
		if errors.Is(err, ErrEmailExists) {
			return nil, fmt.Errorf("el correo del usuario autenticado ya está asociado a otro espejo local: %w", err)
		}
		return nil, err
	}
	return identity, nil
}

func (s *Service) ListUsers(ctx context.Context) ([]User, error) {
	users, err := s.repo.listUsers(ctx)
	if err != nil {
		return nil, err
	}
	if users == nil {
		users = []User{}
	}
	return users, nil
}

// CreateUser crea la identidad en Rauthy y luego registra el espejo local con
// sus roles. Si el registro local falla, elimina la identidad recién creada
// para no dejar una cuenta huérfana en el IdP.
func (s *Service) CreateUser(ctx context.Context, actorSub string, input CreateUserInput) (*User, error) {
	email, err := normalizeEmail(input.Email)
	if err != nil {
		return nil, err
	}
	nombre, err := normalizeName(input.Nombre)
	if err != nil {
		return nil, err
	}
	roleIDs, err := normalizeIDs(input.Roles)
	if err != nil {
		return nil, err
	}
	if err := validateActiveRoles(ctx, s.pool, roleIDs); err != nil {
		return nil, err
	}
	if taken, err := emailTaken(ctx, s.pool, email, ""); err != nil {
		return nil, err
	} else if taken {
		return nil, ErrEmailExists
	}

	created, err := s.rauthy.CreateUser(ctx, rauthy.NewUserInput{Email: email})
	if err != nil {
		return nil, s.mapRauthyError(err)
	}
	sub := strings.TrimSpace(created.ID)

	user, err := s.insertUserMirror(ctx, sub, email, nombre, roleIDs, actorSub)
	if err != nil {
		s.compensateDeleteUser(sub)
		return nil, err
	}

	s.logger.Info("usuario creado", "sub", sub, "actor_sub", actorSub)
	return user, nil
}

func (s *Service) insertUserMirror(ctx context.Context, sub, email, nombre string, roleIDs []string, actorSub string) (*User, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := validateActiveRoles(ctx, tx, roleIDs); err != nil {
		return nil, err
	}
	if !isRauthyID(sub) {
		return nil, fmt.Errorf("Rauthy devolvió un identificador de usuario inválido")
	}
	if taken, err := emailTaken(ctx, tx, email, ""); err != nil {
		return nil, err
	} else if taken {
		return nil, ErrEmailExists
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO authz.usuarios (sub, email, nombre, estado, creado_por_sub, actualizado_por_sub)
		VALUES ($1, $2, $3, 'activo', $4, $4)
	`, sub, email, nombre, actorSub); err != nil {
		if isUniqueViolation(err, "usuarios_email_lower_uidx") {
			return nil, ErrEmailExists
		}
		return nil, err
	}
	if err := replaceUserRoles(ctx, tx, sub, roleIDs, actorSub); err != nil {
		return nil, err
	}
	user, err := loadUser(ctx, tx, sub)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return user, nil
}

// UpdateUser edita los datos, roles y estado del espejo local coordinándose
// con Rauthy. La comprobación RF-40 y la actualización local ocurren dentro de
// una transacción que bloquea el rol administrador: dos desactivaciones
// concurrentes de administradores no pueden dejar la instalación sin ninguno.
func (s *Service) UpdateUser(ctx context.Context, actorSub, targetSub string, input UpdateUserInput) (*User, error) {
	targetSub = strings.TrimSpace(targetSub)
	if !isRauthyID(targetSub) {
		return nil, ErrNotFound
	}
	email, err := normalizeEmail(input.Email)
	if err != nil {
		return nil, err
	}
	nombre, err := normalizeName(input.Nombre)
	if err != nil {
		return nil, err
	}
	roleIDs, err := normalizeIDs(input.Roles)
	if err != nil {
		return nil, err
	}
	if input.Activo == nil {
		return nil, invalid("Debes indicar si el usuario está activo")
	}
	nuevoActivo := *input.Activo

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	adminRoleID, err := lockAdminRole(ctx, tx)
	if err != nil {
		return nil, err
	}
	target, err := getTargetUserForUpdate(ctx, tx, targetSub)
	if err != nil {
		return nil, err
	}
	if err := validateActiveRoles(ctx, tx, roleIDs); err != nil {
		return nil, err
	}
	if taken, err := emailTaken(ctx, tx, email, targetSub); err != nil {
		return nil, err
	} else if taken {
		return nil, ErrEmailExists
	}

	targetTieneAdmin, err := userHasRole(ctx, tx, targetSub, adminRoleID)
	if err != nil {
		return nil, err
	}
	nuevoTieneAdmin := containsString(roleIDs, adminRoleID)
	targetActivo := target.Estado == EstadoActivo
	if !nuevoActivo || !nuevoTieneAdmin {
		if targetActivo && targetTieneAdmin {
			admins, err := countActiveAdmins(ctx, tx, adminRoleID)
			if err != nil {
				return nil, err
			}
			if isLastAdminRemoval(targetActivo, targetTieneAdmin, nuevoActivo, nuevoTieneAdmin, admins) {
				return nil, ErrLastAdmin
			}
		}
	}

	emailChanged := target.Email != email
	enabledChanged := targetActivo != nuevoActivo
	put := make([]rauthy.PatchValue, 0, 2)
	if emailChanged {
		put = append(put, rauthy.PatchValue{Key: "email", Value: email})
	}
	if enabledChanged {
		put = append(put, rauthy.PatchValue{Key: "enabled", Value: nuevoActivo})
	}
	patched := false
	if len(put) > 0 {
		if _, err := s.rauthy.PatchUser(ctx, targetSub, put, nil); err != nil {
			return nil, s.mapRauthyError(err)
		}
		patched = true
	}

	compensate := func() {
		if !patched {
			return
		}
		s.compensateUserPatch(targetSub, target.Email, targetActivo, emailChanged, enabledChanged)
	}

	if err := updateUserRow(ctx, tx, targetSub, email, nombre, nuevoActivo, actorSub); err != nil {
		_ = tx.Rollback(ctx)
		compensate()
		if isUniqueViolation(err, "usuarios_email_lower_uidx") {
			return nil, ErrEmailExists
		}
		return nil, err
	}
	if err := replaceUserRoles(ctx, tx, targetSub, roleIDs, actorSub); err != nil {
		_ = tx.Rollback(ctx)
		compensate()
		return nil, err
	}
	user, err := loadUser(ctx, tx, targetSub)
	if err != nil {
		_ = tx.Rollback(ctx)
		compensate()
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		compensate()
		return nil, err
	}

	s.logger.Info("usuario actualizado", "sub", targetSub, "actor_sub", actorSub)
	return user, nil
}

func (s *Service) compensateDeleteUser(sub string) {
	compCtx, cancel := context.WithTimeout(context.Background(), rauthyCompensationTimeout)
	defer cancel()
	if err := s.rauthy.DeleteUser(compCtx, sub); err != nil {
		s.logger.Error("no se pudo eliminar la identidad de Rauthy tras fallar el alta local", "sub", sub, "error", err)
	}
}

func (s *Service) compensateUserPatch(sub, oldEmail string, oldActivo, emailChanged, enabledChanged bool) {
	put := make([]rauthy.PatchValue, 0, 2)
	if emailChanged {
		put = append(put, rauthy.PatchValue{Key: "email", Value: oldEmail})
	}
	if enabledChanged {
		put = append(put, rauthy.PatchValue{Key: "enabled", Value: oldActivo})
	}
	if len(put) == 0 {
		return
	}
	compCtx, cancel := context.WithTimeout(context.Background(), rauthyCompensationTimeout)
	defer cancel()
	if _, err := s.rauthy.PatchUser(compCtx, sub, put, nil); err != nil {
		s.logger.Error("no se pudo revertir el cambio en Rauthy tras fallar la actualización local", "sub", sub, "error", err)
	}
}

// ListDirectoryUsers devuelve usuarios (opcionalmente filtrados por estado y
// rol, este último por UUID o por nombre sin distinguir mayúsculas). Lo usan
// el directorio público y los endpoints internos de comunicación.
func (s *Service) ListDirectoryUsers(ctx context.Context, estado, rol string) ([]DirectoryUser, error) {
	estado = strings.ToLower(strings.TrimSpace(estado))
	if estado != "" && estado != EstadoActivo && estado != EstadoInactivo {
		return nil, invalid("El estado debe ser «activo» o «inactivo»")
	}
	rol = strings.TrimSpace(rol)
	if rol != "" {
		if isUUID(rol) {
			rol = strings.ToLower(rol)
		} else if utf8.RuneCountInString(rol) > 64 {
			return nil, invalid("El rol indicado no es válido")
		}
	}
	users, err := s.repo.listDirectoryUsers(ctx, estado, rol)
	if err != nil {
		return nil, err
	}
	if users == nil {
		users = []DirectoryUser{}
	}
	return users, nil
}

// GetDirectoryUser devuelve la vista mínima de un usuario por su sub.
func (s *Service) GetDirectoryUser(ctx context.Context, sub string) (*DirectoryUser, error) {
	sub = strings.TrimSpace(sub)
	if !isRauthyID(sub) {
		return nil, ErrNotFound
	}
	return s.repo.getDirectoryUser(ctx, sub)
}

// ListDirectoryRoles devuelve los roles activos para selectores de destinatario.
func (s *Service) ListDirectoryRoles(ctx context.Context) ([]DirectoryRole, error) {
	roles, err := s.repo.listDirectoryRoles(ctx)
	if err != nil {
		return nil, err
	}
	if roles == nil {
		roles = []DirectoryRole{}
	}
	return roles, nil
}

func (s *Service) ListRoles(ctx context.Context) ([]Role, error) {
	roles, err := s.repo.listRoles(ctx)
	if err != nil {
		return nil, err
	}
	if roles == nil {
		roles = []Role{}
	}
	return roles, nil
}

func (s *Service) ListPermissions(ctx context.Context) ([]Permission, error) {
	permissions, err := s.repo.listPermissions(ctx)
	if err != nil {
		return nil, err
	}
	if permissions == nil {
		permissions = []Permission{}
	}
	return permissions, nil
}

// CreateRole crea un rol personalizado (no de sistema) con permisos válidos.
// Los permisos reservados al administrador no pueden concederse a otros roles.
func (s *Service) CreateRole(ctx context.Context, input RoleInput) (*Role, error) {
	nombre, err := normalizeRoleName(input.Nombre)
	if err != nil {
		return nil, err
	}
	descripcion, err := normalizeDescription(input.Descripcion)
	if err != nil {
		return nil, err
	}
	permisos, err := normalizePermissionKeys(input.Permisos)
	if err != nil {
		return nil, err
	}
	if hasAnyReservedPermission(permisos) {
		return nil, ErrReservedPermission
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if taken, err := roleNameTaken(ctx, tx, nombre, ""); err != nil {
		return nil, err
	} else if taken {
		return nil, ErrRoleNameExists
	}
	if err := validatePermissionKeys(ctx, tx, permisos); err != nil {
		return nil, err
	}

	var id string
	if err := tx.QueryRow(ctx, `
		INSERT INTO authz.roles (nombre, descripcion, es_sistema, activo)
		VALUES ($1, NULLIF($2, ''), false, true)
		RETURNING id::text
	`, nombre, descripcion).Scan(&id); err != nil {
		if isUniqueViolation(err, "roles_nombre_lower_uidx") {
			return nil, ErrRoleNameExists
		}
		return nil, err
	}
	if err := replaceRolePermissions(ctx, tx, id, permisos); err != nil {
		return nil, err
	}
	role, err := loadRole(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	s.logger.Info("rol creado", "rol_id", id)
	return role, nil
}

// UpdateRole edita un rol. Los roles de sistema no pueden cambiar de nombre ni
// desactivarse; el rol administrador conserva siempre los permisos de gestión
// y el resto no puede recibir esos permisos reservados.
func (s *Service) UpdateRole(ctx context.Context, id string, input RoleInput) (*Role, error) {
	id = strings.ToLower(strings.TrimSpace(id))
	if !isUUID(id) {
		return nil, ErrNotFound
	}
	nombre, err := normalizeRoleName(input.Nombre)
	if err != nil {
		return nil, err
	}
	descripcion, err := normalizeDescription(input.Descripcion)
	if err != nil {
		return nil, err
	}
	permisos, err := normalizePermissionKeys(input.Permisos)
	if err != nil {
		return nil, err
	}
	if input.Activo == nil {
		return nil, invalid("Debes indicar si el rol está activo")
	}
	activo := *input.Activo

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var (
		existingName string
		esSistema    bool
	)
	err = tx.QueryRow(ctx, `
		SELECT nombre, es_sistema
		FROM authz.roles
		WHERE id = $1
		FOR UPDATE
	`, id).Scan(&existingName, &esSistema)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if esSistema {
		if nombre != existingName {
			return nil, ErrSystemRoleName
		}
		if !activo {
			return nil, ErrSystemRoleDeactivate
		}
	}
	esAdministrador := strings.EqualFold(existingName, "administrador")
	if esAdministrador {
		if !hasAllAdminPermissions(permisos) {
			return nil, ErrAdminPermissions
		}
	} else if hasAnyReservedPermission(permisos) {
		return nil, ErrReservedPermission
	}

	if taken, err := roleNameTaken(ctx, tx, nombre, id); err != nil {
		return nil, err
	} else if taken {
		return nil, ErrRoleNameExists
	}
	if err := validatePermissionKeys(ctx, tx, permisos); err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE authz.roles
		SET nombre = $2,
		    descripcion = NULLIF($3, ''),
		    activo = $4,
		    actualizado_en = now()
		WHERE id = $1
	`, id, nombre, descripcion, activo); err != nil {
		if isUniqueViolation(err, "roles_nombre_lower_uidx") {
			return nil, ErrRoleNameExists
		}
		return nil, err
	}
	if err := replaceRolePermissions(ctx, tx, id, permisos); err != nil {
		return nil, err
	}
	role, err := loadRole(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	s.logger.Info("rol actualizado", "rol_id", id)
	return role, nil
}

// UpdateAvatar valida la imagen, sube el objeto nuevo a MinIO y actualiza los
// metadatos en PostgreSQL. Si falla el registro de metadatos elimina el objeto
// nuevo (compensación) y conserva el avatar anterior; si el registro tiene
// éxito, elimina el objeto anterior. El binario nunca se guarda en PostgreSQL
// (RF-38, RNF-23, RNF-24).
func (s *Service) UpdateAvatar(ctx context.Context, actorSub, targetSub string, data []byte) (*Avatar, error) {
	targetSub = strings.TrimSpace(targetSub)
	if !isRauthyID(targetSub) {
		return nil, ErrNotFound
	}
	if s.avatarStore == nil || s.avatarRepo == nil {
		return nil, ErrStorage
	}
	exists, err := s.avatarRepo.userExists(ctx, targetSub)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}

	img, err := validateAvatarImage(data)
	if err != nil {
		return nil, err
	}
	key, err := newAvatarKey(targetSub, img.Extension)
	if err != nil {
		return nil, err
	}
	if err := s.avatarStore.Put(ctx, key, img.Data, img.Mime); err != nil {
		s.logger.Warn("no se pudo subir el avatar al almacenamiento de objetos", "sub", targetSub, "error", err)
		return nil, ErrStorage
	}

	avatar, oldKey, err := s.avatarRepo.replaceAvatar(ctx, targetSub, key, img.Mime, img.Size, img.Sha256)
	if err != nil {
		// Compensación: el objeto nuevo ya no está referenciado por metadatos.
		s.deleteAvatarObject(key)
		return nil, err
	}
	if oldKey != "" && oldKey != key {
		s.deleteAvatarObject(oldKey)
	}

	s.logger.Info("avatar actualizado",
		"sub", targetSub,
		"actor_sub", actorSub,
		"mime", img.Mime,
		"bytes", img.Size,
	)
	return avatar, nil
}

// GetAvatar devuelve los metadatos y el binario del avatar desde MinIO. Un
// usuario sin avatar devuelve ErrAvatarNotFound; un fallo del almacenamiento
// devuelve ErrStorage (fail-closed).
func (s *Service) GetAvatar(ctx context.Context, targetSub string) (*Avatar, []byte, error) {
	targetSub = strings.TrimSpace(targetSub)
	if !isRauthyID(targetSub) {
		return nil, nil, ErrAvatarNotFound
	}
	if s.avatarStore == nil || s.avatarRepo == nil {
		return nil, nil, ErrStorage
	}
	avatar, key, err := s.avatarRepo.getAvatar(ctx, targetSub)
	if err != nil {
		return nil, nil, err
	}
	data, err := s.avatarStore.Get(ctx, key)
	if err != nil {
		s.logger.Warn("no se pudo leer el avatar desde el almacenamiento de objetos", "sub", targetSub, "error", err)
		return nil, nil, ErrStorage
	}
	return avatar, data, nil
}

func (s *Service) deleteAvatarObject(key string) {
	if s.avatarStore == nil || key == "" {
		return
	}
	cleanupCtx, cancel := context.WithTimeout(context.Background(), avatarCleanupTimeout)
	defer cancel()
	if err := s.avatarStore.Delete(cleanupCtx, key); err != nil {
		s.logger.Error("no se pudo eliminar un objeto de avatar en el almacenamiento", "error", err)
	}
}

func (s *Service) mapRauthyError(err error) error {
	var apiErr *rauthy.APIError
	if errors.As(err, &apiErr) {
		s.logger.Warn("la Admin API de Rauthy rechazó la operación", "status", apiErr.StatusCode)
		switch apiErr.StatusCode {
		case http.StatusConflict:
			return ErrEmailExists
		case http.StatusBadRequest, http.StatusUnprocessableEntity:
			return invalid("Rauthy rechazó los datos del usuario")
		default:
			return fmt.Errorf("%w (HTTP %d)", ErrUpstream, apiErr.StatusCode)
		}
	}
	s.logger.Warn("no se pudo contactar con la Admin API de Rauthy")
	return ErrUpstream
}

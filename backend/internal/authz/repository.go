package authz

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// querier abstrae las operaciones comunes de *pgxpool.Pool y pgx.Tx para que
// las consultas puedan ejecutarse dentro o fuera de una transacción.
type querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type repository struct {
	pool *pgxpool.Pool
}

func newRepository(pool *pgxpool.Pool) *repository {
	return &repository{pool: pool}
}

func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	if pgErr.Code != "23505" {
		return false
	}
	return constraint == "" || pgErr.ConstraintName == constraint
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}

// ensureUser sincroniza el espejo local del usuario autenticado. Si el sub aún
// no existe, crea el registro con los claims del JWT y le asigna el rol
// administrador (solo si coincide con el correo inicial configurado) o, por
// defecto, el rol consulta. Si ya existe, no sobrescribe los datos editados
// desde SCISIE. Todo ocurre en una transacción para no dejar usuarios sin rol.
func (r *repository) ensureUser(ctx context.Context, sub, email, nombre, initialAdminEmail string) (*Identity, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM authz.usuarios WHERE sub = $1)`, sub).Scan(&exists); err != nil {
		return nil, err
	}

	if !exists {
		tag, err := tx.Exec(ctx, `
			INSERT INTO authz.usuarios (sub, email, nombre, estado)
			VALUES ($1, $2, $3, 'activo')
			ON CONFLICT (sub) DO NOTHING
		`, sub, email, nombre)
		if err != nil {
			if isUniqueViolation(err, "usuarios_email_lower_uidx") {
				return nil, ErrEmailExists
			}
			return nil, err
		}
		if tag.RowsAffected() > 0 {
			roleName := "consulta"
			if initialAdminEmail != "" && strings.EqualFold(email, initialAdminEmail) {
				roleName = "administrador"
			}
			var roleID string
			if err := tx.QueryRow(ctx, `
				SELECT id::text FROM authz.roles
				WHERE lower(nombre) = lower($1) AND activo = true
			`, roleName).Scan(&roleID); err != nil {
				return nil, fmt.Errorf("no se encontró el rol inicial %q: %w", roleName, err)
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO authz.usuario_roles (usuario_sub, rol_id)
				VALUES ($1, $2)
				ON CONFLICT DO NOTHING
			`, sub, roleID); err != nil {
				return nil, err
			}
		}
	}

	identity, err := loadIdentity(ctx, tx, sub)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return identity, nil
}

func loadIdentity(ctx context.Context, q querier, sub string) (*Identity, error) {
	identity := &Identity{Roles: []RoleRef{}, Permisos: []string{}, permissionSet: map[string]struct{}{}}
	var (
		avatarMime    sql.NullString
		avatarSize    sql.NullInt64
		avatarHash    sql.NullString
		avatarUpdated sql.NullTime
	)
	err := q.QueryRow(ctx, `
		SELECT u.sub::text, u.email, u.nombre, u.estado,
		       a.mime, a.tamano_bytes, a.sha256, a.actualizado_en
		FROM authz.usuarios u
		LEFT JOIN authz.avatares a ON a.usuario_sub = u.sub
		WHERE u.sub = $1
	`, sub).Scan(
		&identity.Sub, &identity.Email, &identity.Nombre, &identity.Estado,
		&avatarMime, &avatarSize, &avatarHash, &avatarUpdated,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	identity.Avatar = nullableAvatar(avatarMime, avatarSize, avatarHash, avatarUpdated)

	roles, err := queryRoleRefs(ctx, q, sub)
	if err != nil {
		return nil, err
	}
	identity.Roles = roles

	rows, err := q.Query(ctx, `
		SELECT DISTINCT rp.permiso_clave
		FROM authz.usuario_roles ur
		JOIN authz.roles r ON r.id = ur.rol_id AND r.activo = true
		JOIN authz.rol_permisos rp ON rp.rol_id = r.id
		WHERE ur.usuario_sub = $1
		ORDER BY rp.permiso_clave
	`, sub)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, err
		}
		identity.Permisos = append(identity.Permisos, key)
		identity.permissionSet[key] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return identity, nil
}

func queryRoleRefs(ctx context.Context, q querier, sub string) ([]RoleRef, error) {
	rows, err := q.Query(ctx, `
		SELECT r.id::text, r.nombre, r.activo
		FROM authz.usuario_roles ur
		JOIN authz.roles r ON r.id = ur.rol_id
		WHERE ur.usuario_sub = $1
		ORDER BY r.es_sistema DESC, lower(r.nombre)
	`, sub)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	roles := []RoleRef{}
	for rows.Next() {
		var role RoleRef
		if err := rows.Scan(&role.ID, &role.Nombre, &role.Activo); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return roles, nil
}

func loadUser(ctx context.Context, q querier, sub string) (*User, error) {
	user := &User{Roles: []RoleRef{}}
	var (
		desactivado  sql.NullTime
		avatarMime   sql.NullString
		avatarSize   sql.NullInt64
		avatarHash   sql.NullString
		avatarUpdate sql.NullTime
	)
	err := q.QueryRow(ctx, `
		SELECT u.sub::text, u.email, u.nombre, u.estado, u.desactivado_en,
		       u.creado_en, u.actualizado_en,
		       a.mime, a.tamano_bytes, a.sha256, a.actualizado_en
		FROM authz.usuarios u
		LEFT JOIN authz.avatares a ON a.usuario_sub = u.sub
		WHERE u.sub = $1
	`, sub).Scan(
		&user.Sub, &user.Email, &user.Nombre, &user.Estado,
		&desactivado, &user.CreadoEn, &user.ActualizadoEn,
		&avatarMime, &avatarSize, &avatarHash, &avatarUpdate,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if desactivado.Valid {
		t := desactivado.Time
		user.DesactivadoEn = &t
	}
	user.Avatar = nullableAvatar(avatarMime, avatarSize, avatarHash, avatarUpdate)
	roles, err := queryRoleRefs(ctx, q, sub)
	if err != nil {
		return nil, err
	}
	user.Roles = roles
	return user, nil
}

func nullableAvatar(mime sql.NullString, size sql.NullInt64, hash sql.NullString, updated sql.NullTime) *Avatar {
	if !mime.Valid || !size.Valid || !hash.Valid || !updated.Valid {
		return nil
	}
	return &Avatar{
		Mime:          mime.String,
		TamanoBytes:   int(size.Int64),
		Sha256:        hash.String,
		ActualizadoEn: updated.Time,
	}
}

func (r *repository) listUsers(ctx context.Context) ([]User, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT u.sub::text, u.email, u.nombre, u.estado, u.desactivado_en,
		       u.creado_en, u.actualizado_en,
		       a.mime, a.tamano_bytes, a.sha256, a.actualizado_en,
		       r.id::text, r.nombre, r.activo
		FROM authz.usuarios u
		LEFT JOIN authz.avatares a ON a.usuario_sub = u.sub
		LEFT JOIN authz.usuario_roles ur ON ur.usuario_sub = u.sub
		LEFT JOIN authz.roles r ON r.id = ur.rol_id
		ORDER BY lower(u.nombre), lower(u.email), r.nombre
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []User{}
	indexBySub := map[string]int{}
	for rows.Next() {
		var (
			user         User
			desactivado  sql.NullTime
			avatarMime   sql.NullString
			avatarSize   sql.NullInt64
			avatarHash   sql.NullString
			avatarUpdate sql.NullTime
			roleID       sql.NullString
			roleName     sql.NullString
			roleActivo   sql.NullBool
		)
		if err := rows.Scan(
			&user.Sub, &user.Email, &user.Nombre, &user.Estado, &desactivado,
			&user.CreadoEn, &user.ActualizadoEn,
			&avatarMime, &avatarSize, &avatarHash, &avatarUpdate,
			&roleID, &roleName, &roleActivo,
		); err != nil {
			return nil, err
		}
		if desactivado.Valid {
			t := desactivado.Time
			user.DesactivadoEn = &t
		}
		user.Avatar = nullableAvatar(avatarMime, avatarSize, avatarHash, avatarUpdate)
		user.Roles = []RoleRef{}

		idx, ok := indexBySub[user.Sub]
		if !ok {
			idx = len(users)
			indexBySub[user.Sub] = idx
			users = append(users, user)
		}
		if roleID.Valid && roleName.Valid {
			users[idx].Roles = append(users[idx].Roles, RoleRef{
				ID:     roleID.String,
				Nombre: roleName.String,
				Activo: roleActivo.Bool,
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return users, nil
}

func (r *repository) listRoles(ctx context.Context) ([]Role, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, nombre, COALESCE(descripcion, ''), es_sistema, activo, creado_en, actualizado_en
		FROM authz.roles
		ORDER BY es_sistema DESC, lower(nombre)
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	roles := []Role{}
	indexByID := map[string]int{}
	for rows.Next() {
		var role Role
		if err := rows.Scan(
			&role.ID, &role.Nombre, &role.Descripcion, &role.EsSistema,
			&role.Activo, &role.CreadoEn, &role.ActualizadoEn,
		); err != nil {
			return nil, err
		}
		role.Permisos = []string{}
		indexByID[role.ID] = len(roles)
		roles = append(roles, role)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	permRows, err := r.pool.Query(ctx, `
		SELECT rp.rol_id::text, rp.permiso_clave
		FROM authz.rol_permisos rp
		JOIN authz.permisos p ON p.clave = rp.permiso_clave
		ORDER BY rp.rol_id, p.modulo, p.clave
	`)
	if err != nil {
		return nil, err
	}
	defer permRows.Close()
	for permRows.Next() {
		var roleID, key string
		if err := permRows.Scan(&roleID, &key); err != nil {
			return nil, err
		}
		if idx, ok := indexByID[roleID]; ok {
			roles[idx].Permisos = append(roles[idx].Permisos, key)
		}
	}
	if err := permRows.Err(); err != nil {
		return nil, err
	}
	return roles, nil
}

func loadRole(ctx context.Context, q querier, id string) (*Role, error) {
	role := &Role{Permisos: []string{}}
	err := q.QueryRow(ctx, `
		SELECT id::text, nombre, COALESCE(descripcion, ''), es_sistema, activo, creado_en, actualizado_en
		FROM authz.roles
		WHERE id = $1
	`, id).Scan(
		&role.ID, &role.Nombre, &role.Descripcion, &role.EsSistema,
		&role.Activo, &role.CreadoEn, &role.ActualizadoEn,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	rows, err := q.Query(ctx, `
		SELECT rp.permiso_clave
		FROM authz.rol_permisos rp
		JOIN authz.permisos p ON p.clave = rp.permiso_clave
		WHERE rp.rol_id = $1
		ORDER BY p.modulo, p.clave
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, err
		}
		role.Permisos = append(role.Permisos, key)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return role, nil
}

func (r *repository) listDirectoryUsers(ctx context.Context, estado, rol string) ([]DirectoryUser, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT u.sub, u.nombre, u.email, u.estado
		FROM authz.usuarios u
		WHERE ($1 = '' OR u.estado = $1)
		  AND ($2 = '' OR EXISTS (
			SELECT 1
			FROM authz.usuario_roles ur
			JOIN authz.roles r ON r.id = ur.rol_id
			WHERE ur.usuario_sub = u.sub
			  AND (r.id::text = $2 OR lower(r.nombre) = lower($2))
		  ))
		ORDER BY lower(u.nombre), lower(u.email)
	`, estado, rol)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []DirectoryUser{}
	for rows.Next() {
		var user DirectoryUser
		if err := rows.Scan(&user.Sub, &user.Nombre, &user.Email, &user.Estado); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func (r *repository) getDirectoryUser(ctx context.Context, sub string) (*DirectoryUser, error) {
	var user DirectoryUser
	err := r.pool.QueryRow(ctx, `
		SELECT sub, nombre, email, estado
		FROM authz.usuarios
		WHERE sub = $1
	`, sub).Scan(&user.Sub, &user.Nombre, &user.Email, &user.Estado)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *repository) listDirectoryRoles(ctx context.Context) ([]DirectoryRole, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, nombre
		FROM authz.roles
		WHERE activo = true
		ORDER BY lower(nombre)
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	roles := []DirectoryRole{}
	for rows.Next() {
		var role DirectoryRole
		if err := rows.Scan(&role.ID, &role.Nombre); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, rows.Err()
}

func (r *repository) listPermissions(ctx context.Context) ([]Permission, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT clave, modulo, descripcion
		FROM authz.permisos
		ORDER BY modulo, clave
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	permissions := []Permission{}
	for rows.Next() {
		var p Permission
		if err := rows.Scan(&p.Clave, &p.Modulo, &p.Descripcion); err != nil {
			return nil, err
		}
		p.ReservadoAdministrador = isReservedPermission(p.Clave)
		permissions = append(permissions, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return permissions, nil
}

func validateActiveRoles(ctx context.Context, q querier, roleIDs []string) error {
	rows, err := q.Query(ctx, `
		SELECT id::text, activo
		FROM authz.roles
		WHERE id::text = ANY($1::text[])
	`, roleIDs)
	if err != nil {
		return err
	}
	defer rows.Close()

	found := map[string]bool{}
	for rows.Next() {
		var id string
		var activo bool
		if err := rows.Scan(&id, &activo); err != nil {
			return err
		}
		found[strings.ToLower(id)] = activo
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range roleIDs {
		activo, ok := found[strings.ToLower(id)]
		if !ok {
			return invalid("Uno de los roles seleccionados no existe")
		}
		if !activo {
			return invalid("No se pueden asignar roles inactivos")
		}
	}
	return nil
}

func validatePermissionKeys(ctx context.Context, q querier, keys []string) error {
	rows, err := q.Query(ctx, `SELECT clave FROM authz.permisos WHERE clave = ANY($1::text[])`, keys)
	if err != nil {
		return err
	}
	defer rows.Close()

	found := map[string]struct{}{}
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return err
		}
		found[key] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, key := range keys {
		if _, ok := found[key]; !ok {
			return invalid("Uno de los permisos seleccionados no existe")
		}
	}
	return nil
}

func emailTaken(ctx context.Context, q querier, email, excludeSub string) (bool, error) {
	var exists bool
	err := q.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM authz.usuarios
			WHERE lower(email) = lower($1) AND ($2 = '' OR sub::text <> $2)
		)
	`, email, excludeSub).Scan(&exists)
	return exists, err
}

func lockAdminRole(ctx context.Context, tx pgx.Tx) (string, error) {
	var id string
	err := tx.QueryRow(ctx, `
		SELECT id::text FROM authz.roles
		WHERE lower(nombre) = 'administrador'
		FOR UPDATE
	`).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", fmt.Errorf("no se encontró el rol administrador")
		}
		return "", err
	}
	return id, nil
}

func countActiveAdmins(ctx context.Context, q querier, adminRoleID string) (int, error) {
	var count int
	err := q.QueryRow(ctx, `
		SELECT COUNT(DISTINCT u.sub)
		FROM authz.usuarios u
		JOIN authz.usuario_roles ur ON ur.usuario_sub = u.sub
		WHERE ur.rol_id = $1 AND u.estado = 'activo'
	`, adminRoleID).Scan(&count)
	return count, err
}

func userHasRole(ctx context.Context, q querier, sub, roleID string) (bool, error) {
	var exists bool
	err := q.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM authz.usuario_roles
			WHERE usuario_sub = $1 AND rol_id = $2
		)
	`, sub, roleID).Scan(&exists)
	return exists, err
}

func replaceRolePermissions(ctx context.Context, tx pgx.Tx, roleID string, keys []string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM authz.rol_permisos WHERE rol_id = $1`, roleID); err != nil {
		return err
	}
	ordered := append([]string(nil), keys...)
	sort.Strings(ordered)
	for _, key := range ordered {
		if _, err := tx.Exec(ctx, `
			INSERT INTO authz.rol_permisos (rol_id, permiso_clave) VALUES ($1, $2)
		`, roleID, key); err != nil {
			return err
		}
	}
	return nil
}

func replaceUserRoles(ctx context.Context, tx pgx.Tx, sub string, roleIDs []string, actorSub string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM authz.usuario_roles WHERE usuario_sub = $1`, sub); err != nil {
		return err
	}
	ordered := append([]string(nil), roleIDs...)
	sort.Strings(ordered)
	for _, roleID := range ordered {
		if _, err := tx.Exec(ctx, `
			INSERT INTO authz.usuario_roles (usuario_sub, rol_id, asignado_por_sub)
			VALUES ($1, $2, $3)
		`, sub, roleID, actorSub); err != nil {
			return err
		}
	}
	return nil
}

// getTargetUserForUpdate bloquea la fila del usuario objetivo dentro de la
// transacción de edición para que dos cambios concurrentes no se pisen.
func getTargetUserForUpdate(ctx context.Context, tx pgx.Tx, sub string) (*User, error) {
	var (
		user        User
		desactivado sql.NullTime
	)
	err := tx.QueryRow(ctx, `
		SELECT sub::text, email, nombre, estado, desactivado_en, creado_en, actualizado_en
		FROM authz.usuarios
		WHERE sub = $1
		FOR UPDATE
	`, sub).Scan(
		&user.Sub, &user.Email, &user.Nombre, &user.Estado,
		&desactivado, &user.CreadoEn, &user.ActualizadoEn,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if desactivado.Valid {
		t := desactivado.Time
		user.DesactivadoEn = &t
	}
	return &user, nil
}

// updateUserRow actualiza el espejo local. desactivado_en se conserva en una
// desactivación idempotente y se limpia al reactivar.
func updateUserRow(ctx context.Context, tx pgx.Tx, sub, email, nombre string, activo bool, actorSub string) error {
	estado := EstadoInactivo
	if activo {
		estado = EstadoActivo
	}
	_, err := tx.Exec(ctx, `
		UPDATE authz.usuarios
		SET email = $2,
		    nombre = $3,
		    estado = $4,
		    desactivado_en = CASE
		        WHEN $4 = 'inactivo' THEN COALESCE(desactivado_en, now())
		        ELSE NULL
		    END,
		    actualizado_por_sub = $5,
		    actualizado_en = now()
		WHERE sub = $1
	`, sub, email, nombre, estado, actorSub)
	return err
}

func roleNameTaken(ctx context.Context, q querier, name, excludeID string) (bool, error) {
	var exists bool
	err := q.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM authz.roles
			WHERE lower(nombre) = lower($1) AND ($2 = '' OR id::text <> $2)
		)
	`, name, excludeID).Scan(&exists)
	return exists, err
}

func (r *repository) userExists(ctx context.Context, sub string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM authz.usuarios WHERE sub = $1)
	`, sub).Scan(&exists)
	return exists, err
}

// getAvatar devuelve los metadatos del avatar de un usuario y la clave del
// objeto en MinIO. Si el usuario no tiene avatar devuelve ErrAvatarNotFound.
func (r *repository) getAvatar(ctx context.Context, sub string) (*Avatar, string, error) {
	var (
		avatar    Avatar
		objectKey string
	)
	err := r.pool.QueryRow(ctx, `
		SELECT objeto_clave, mime, tamano_bytes, sha256, actualizado_en
		FROM authz.avatares
		WHERE usuario_sub = $1
	`, sub).Scan(
		&objectKey, &avatar.Mime, &avatar.TamanoBytes, &avatar.Sha256, &avatar.ActualizadoEn,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, "", ErrAvatarNotFound
		}
		return nil, "", err
	}
	return &avatar, objectKey, nil
}

// replaceAvatar inserta o actualiza los metadatos del avatar dentro de una
// transacción y devuelve los metadatos nuevos junto con la clave del objeto
// anterior (vacía si no había avatar). El objeto nuevo ya debe existir en
// MinIO; el llamador elimina el objeto anterior después de confirmar.
func (r *repository) replaceAvatar(ctx context.Context, sub, objectKey, mime string, size int, sha256Hex string) (*Avatar, string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var exists bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM authz.usuarios WHERE sub = $1)
	`, sub).Scan(&exists); err != nil {
		return nil, "", err
	}
	if !exists {
		return nil, "", ErrNotFound
	}

	var oldKey sql.NullString
	err = tx.QueryRow(ctx, `
		SELECT objeto_clave
		FROM authz.avatares
		WHERE usuario_sub = $1
		FOR UPDATE
	`, sub).Scan(&oldKey)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, "", err
	}

	var avatar Avatar
	err = tx.QueryRow(ctx, `
		INSERT INTO authz.avatares (usuario_sub, objeto_clave, mime, tamano_bytes, sha256, actualizado_en)
		VALUES ($1, $2, $3, $4, $5, now())
		ON CONFLICT (usuario_sub) DO UPDATE
		SET objeto_clave = EXCLUDED.objeto_clave,
		    mime = EXCLUDED.mime,
		    tamano_bytes = EXCLUDED.tamano_bytes,
		    sha256 = EXCLUDED.sha256,
		    actualizado_en = now()
		RETURNING mime, tamano_bytes, sha256, actualizado_en
	`, sub, objectKey, mime, size, sha256Hex).Scan(
		&avatar.Mime, &avatar.TamanoBytes, &avatar.Sha256, &avatar.ActualizadoEn,
	)
	if err != nil {
		if isForeignKeyViolation(err) {
			return nil, "", ErrNotFound
		}
		return nil, "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, "", err
	}
	return &avatar, oldKey.String, nil
}

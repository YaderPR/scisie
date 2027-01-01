package authz

import (
	"context"
	"errors"
	"net/mail"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	EstadoActivo   = "activo"
	EstadoInactivo = "inactivo"
)

// Permisos reservados al rol predefinido administrador. Se comprueban en el
// servicio para que ningún otro rol pueda asumir la administración de usuarios
// y roles, y para que el propio administrador no pueda quedarse sin ellos.
var reservedAdminPermissions = []string{"usuarios.gestionar", "roles.gestionar"}

// Errores de negocio del dominio authz. Los handlers los traducen a códigos
// HTTP concretos; nunca se exponen errores internos de base de datos.
var (
	ErrNotFound             = errors.New("recurso no encontrado")
	ErrEmailExists          = errors.New("ya existe un usuario con ese correo")
	ErrRoleNameExists       = errors.New("ya existe un rol con ese nombre")
	ErrLastAdmin            = errors.New("no se puede desactivar ni quitar el rol administrador al último administrador activo")
	ErrSystemRoleName       = errors.New("no se puede cambiar el nombre de un rol del sistema")
	ErrSystemRoleDeactivate = errors.New("no se puede desactivar un rol del sistema")
	ErrAdminPermissions     = errors.New("el rol administrador debe conservar los permisos usuarios.gestionar y roles.gestionar")
	ErrReservedPermission   = errors.New("los permisos usuarios.gestionar y roles.gestionar están reservados al rol administrador")
	ErrUpstream             = errors.New("el servicio de identidad no está disponible")
	ErrAvatarNotFound       = errors.New("el usuario no tiene avatar")
	ErrAvatarTooLarge       = errors.New("el avatar no puede superar 512 KB")
	ErrStorage              = errors.New("el almacenamiento de imágenes no está disponible")
)

// ValidationError representa una entrada inválida del cliente (HTTP 400).
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func invalid(message string) error { return &ValidationError{Message: message} }

// RoleRef es la referencia resumida de un rol asignado a un usuario.
type RoleRef struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Activo bool   `json:"activo"`
}

// Avatar contiene los metadatos del avatar de un usuario. El binario vive en
// MinIO; la clave del objeto no se expone en la API (RNF-24).
type Avatar struct {
	Mime          string    `json:"mime"`
	TamanoBytes   int       `json:"tamano_bytes"`
	Sha256        string    `json:"sha256"`
	ActualizadoEn time.Time `json:"actualizado_en"`
}

// User es el espejo local de una identidad de Rauthy.
type User struct {
	Sub           string     `json:"sub"`
	Email         string     `json:"email"`
	Nombre        string     `json:"nombre"`
	Estado        string     `json:"estado"`
	DesactivadoEn *time.Time `json:"desactivado_en,omitempty"`
	Avatar        *Avatar    `json:"avatar"`
	Roles         []RoleRef  `json:"roles"`
	CreadoEn      time.Time  `json:"creado_en"`
	ActualizadoEn time.Time  `json:"actualizado_en"`
}

// Role es un rol de negocio de SCISIE con sus permisos granulares.
type Role struct {
	ID            string    `json:"id"`
	Nombre        string    `json:"nombre"`
	Descripcion   string    `json:"descripcion"`
	EsSistema     bool      `json:"es_sistema"`
	Activo        bool      `json:"activo"`
	Permisos      []string  `json:"permisos"`
	CreadoEn      time.Time `json:"creado_en"`
	ActualizadoEn time.Time `json:"actualizado_en"`
}

// DirectoryUser es la vista mínima de un usuario para directorios internos y
// públicos (selección de destinatarios de mensajería y comunicados). No expone
// roles, avatar ni datos de auditoría.
type DirectoryUser struct {
	Sub    string `json:"sub"`
	Nombre string `json:"nombre"`
	Email  string `json:"email"`
	Estado string `json:"estado,omitempty"`
}

// DirectoryRole es la referencia mínima de un rol activo para selectores.
type DirectoryRole struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
}

// Permission es una entrada del catálogo de permisos.
type Permission struct {
	Clave                  string `json:"clave"`
	Modulo                 string `json:"modulo"`
	Descripcion            string `json:"descripcion"`
	ReservadoAdministrador bool   `json:"reservado_administrador"`
}

// Identity es la identidad ya sincronizada y autorizada para una petición.
type Identity struct {
	Sub           string
	Email         string
	Nombre        string
	Estado        string
	Avatar        *Avatar
	Roles         []RoleRef
	Permisos      []string
	permissionSet map[string]struct{}
}

// HasPermission indica si la identidad posee el permiso solicitado.
func (i *Identity) HasPermission(permission string) bool {
	if i == nil {
		return false
	}
	_, ok := i.permissionSet[permission]
	return ok
}

// CreateUserInput contiene los datos validados de un alta de usuario.
type CreateUserInput struct {
	Email  string
	Nombre string
	Roles  []string
}

// UpdateUserInput contiene los datos completos de la edición de un usuario.
type UpdateUserInput struct {
	Email  string
	Nombre string
	Roles  []string
	Activo *bool
}

// RoleInput contiene los datos de alta o edición de un rol.
type RoleInput struct {
	Nombre      string
	Descripcion string
	Permisos    []string
	Activo      *bool
}

func normalizeEmail(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", invalid("El correo electrónico es obligatorio")
	}
	if len(trimmed) > 254 {
		return "", invalid("El correo electrónico es demasiado largo")
	}
	addr, err := mail.ParseAddress(trimmed)
	if err != nil || addr.Address != trimmed || addr.Name != "" {
		return "", invalid("El correo electrónico no tiene un formato válido")
	}
	at := strings.LastIndex(addr.Address, "@")
	if at <= 0 || at == len(addr.Address)-1 {
		return "", invalid("El correo electrónico no tiene un formato válido")
	}
	domain := addr.Address[at+1:]
	if !strings.Contains(domain, ".") || strings.ContainsAny(addr.Address, " \t\r\n") {
		return "", invalid("El correo electrónico no tiene un formato válido")
	}
	return strings.ToLower(addr.Address), nil
}

func normalizeName(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	length := utf8.RuneCountInString(trimmed)
	if length == 0 {
		return "", invalid("El nombre es obligatorio")
	}
	if length > 120 {
		return "", invalid("El nombre no puede superar 120 caracteres")
	}
	for _, r := range trimmed {
		if unicode.IsControl(r) {
			return "", invalid("El nombre contiene caracteres no permitidos")
		}
	}
	return trimmed, nil
}

func normalizeRoleName(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	length := utf8.RuneCountInString(trimmed)
	if length < 2 || length > 64 {
		return "", invalid("El nombre del rol debe tener entre 2 y 64 caracteres")
	}
	for _, r := range trimmed {
		if unicode.IsControl(r) {
			return "", invalid("El nombre del rol contiene caracteres no permitidos")
		}
	}
	return trimmed, nil
}

func normalizeDescription(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) > 255 {
		return "", invalid("La descripción no puede superar 255 caracteres")
	}
	for _, r := range trimmed {
		if unicode.IsControl(r) && r != '\n' {
			return "", invalid("La descripción contiene caracteres no permitidos")
		}
	}
	return trimmed, nil
}

func normalizeIDs(raw []string) ([]string, error) {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		id := strings.TrimSpace(item)
		if id == "" {
			continue
		}
		if !isUUID(id) {
			return nil, invalid("Uno de los roles seleccionados no es válido")
		}
		id = strings.ToLower(id)
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	if len(out) == 0 {
		return nil, invalid("Debes asignar al menos un rol")
	}
	sort.Strings(out)
	return out, nil
}

func normalizePermissionKeys(raw []string) ([]string, error) {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		key := strings.TrimSpace(item)
		if key == "" {
			continue
		}
		if len(key) > 64 {
			return nil, invalid("Uno de los permisos seleccionados no es válido")
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, key)
	}
	if len(out) == 0 {
		return nil, invalid("Debes seleccionar al menos un permiso")
	}
	sort.Strings(out)
	return out, nil
}

func containsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func isReservedPermission(key string) bool {
	return containsString(reservedAdminPermissions, key)
}

func hasAllAdminPermissions(perms []string) bool {
	for _, required := range reservedAdminPermissions {
		if !containsString(perms, required) {
			return false
		}
	}
	return true
}

func hasAnyReservedPermission(perms []string) bool {
	for _, key := range perms {
		if isReservedPermission(key) {
			return true
		}
	}
	return false
}

// isRauthyID valida el identificador de usuario emitido por Rauthy: 24
// caracteres alfanuméricos ASCII, sensibles a mayúsculas y minúsculas. No es
// un UUID: se usa tal cual como sub del token y clave del espejo local.
func isRauthyID(value string) bool {
	if len(value) != 24 {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
			return false
		}
	}
	return true
}

// isUUID valida el formato textual canónico de un UUID (8-4-4-4-12 hex).
func isUUID(value string) bool {
	if len(value) != 36 {
		return false
	}
	for i, r := range value {
		switch i {
		case 8, 13, 18, 23:
			if r != '-' {
				return false
			}
		default:
			if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
				return false
			}
		}
	}
	return true
}

// isLastAdminRemoval aplica la invariante RF-40 de forma pura: indica si una
// edición sobre el usuario objetivo dejaría la instalación sin administradores
// activos. Se usa dentro de la transacción bloqueada del servicio.
func isLastAdminRemoval(targetActivo, targetTieneAdmin, nuevoActivo, nuevoTieneAdmin bool, administradoresActivos int) bool {
	targetEsAdminActivo := targetActivo && targetTieneAdmin
	seguiraSiendoAdminActivo := nuevoActivo && nuevoTieneAdmin
	if !targetEsAdminActivo || seguiraSiendoAdminActivo {
		return false
	}
	return administradoresActivos <= 1
}

// AuthzService es el contrato que consumen los handlers y el middleware de
// identidad; permite probarlos con dobles sin base de datos.
type AuthzService interface {
	Authenticate(ctx context.Context, sub, email string) (*Identity, error)
	ListUsers(ctx context.Context) ([]User, error)
	CreateUser(ctx context.Context, actorSub string, input CreateUserInput) (*User, error)
	UpdateUser(ctx context.Context, actorSub, targetSub string, input UpdateUserInput) (*User, error)
	ListRoles(ctx context.Context) ([]Role, error)
	CreateRole(ctx context.Context, input RoleInput) (*Role, error)
	UpdateRole(ctx context.Context, id string, input RoleInput) (*Role, error)
	ListPermissions(ctx context.Context) ([]Permission, error)
	UpdateAvatar(ctx context.Context, actorSub, targetSub string, data []byte) (*Avatar, error)
	GetAvatar(ctx context.Context, targetSub string) (*Avatar, []byte, error)
	ListDirectoryUsers(ctx context.Context, estado, rol string) ([]DirectoryUser, error)
	GetDirectoryUser(ctx context.Context, sub string) (*DirectoryUser, error)
	ListDirectoryRoles(ctx context.Context) ([]DirectoryRole, error)
}

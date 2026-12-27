package authz

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeEmail(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "minúsculas y espacios", input: "  Persona@Example.COM ", want: "persona@example.com"},
		{name: "vacío", input: "   ", wantErr: true},
		{name: "sin arroba", input: "persona.example.com", wantErr: true},
		{name: "sin dominio con punto", input: "persona@localhost", wantErr: true},
		{name: "con nombre visible", input: "Persona <persona@example.com>", wantErr: true},
		{name: "con espacio interno", input: "per sona@example.com", wantErr: true},
		{name: "demasiado largo", input: strings.Repeat("a", 250) + "@example.com", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeEmail(tc.input)
			if tc.wantErr {
				var validationErr *ValidationError
				if !errors.As(err, &validationErr) {
					t.Fatalf("se esperaba ValidationError; se obtuvo %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if got != tc.want {
				t.Fatalf("normalizeEmail(%q) = %q; se esperaba %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestNormalizeName(t *testing.T) {
	if got, err := normalizeName("  Ana Pérez  "); err != nil || got != "Ana Pérez" {
		t.Fatalf("normalizeName = %q, %v", got, err)
	}
	for _, bad := range []string{"", "   ", "Ana\x00Pérez", strings.Repeat("é", 121)} {
		if _, err := normalizeName(bad); err == nil {
			t.Fatalf("se esperaba error para %q", bad)
		}
	}
}

func TestNormalizeRoleName(t *testing.T) {
	if got, err := normalizeRoleName("  Soporte técnico  "); err != nil || got != "Soporte técnico" {
		t.Fatalf("normalizeRoleName = %q, %v", got, err)
	}
	for _, bad := range []string{"a", "  a  ", "rol\nmalo", strings.Repeat("x", 65)} {
		if _, err := normalizeRoleName(bad); err == nil {
			t.Fatalf("se esperaba error para %q", bad)
		}
	}
}

func TestNormalizeIDsYNormalizePermissionKeys(t *testing.T) {
	ids, err := normalizeIDs([]string{
		" 22222222-2222-4222-8222-222222222222 ",
		"11111111-1111-4111-8111-111111111111",
		"11111111-1111-4111-8111-111111111111",
		"",
	})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(ids) != 2 || ids[0] != "11111111-1111-4111-8111-111111111111" || ids[1] != "22222222-2222-4222-8222-222222222222" {
		t.Fatalf("ids = %v", ids)
	}
	if _, err := normalizeIDs([]string{"no-es-uuid"}); err == nil {
		t.Fatal("se esperaba error con UUID inválido")
	}
	if _, err := normalizeIDs(nil); err == nil {
		t.Fatal("se esperaba error sin roles")
	}

	perms, err := normalizePermissionKeys([]string{"reportes.ver", "dashboard.ver", "reportes.ver", " "})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(perms) != 2 || perms[0] != "dashboard.ver" || perms[1] != "reportes.ver" {
		t.Fatalf("permisos = %v", perms)
	}
	if _, err := normalizePermissionKeys(nil); err == nil {
		t.Fatal("se esperaba error sin permisos")
	}
}

func TestIsRauthyID(t *testing.T) {
	valid := []string{
		"6zvIxhQH5tk3b4QQVPBsTAnC",
		"ABCDEFGHIJKLMNOPQRSTUVWX",
		"0123456789abcdefghijklmn",
	}
	for _, value := range valid {
		if !isRauthyID(value) {
			t.Fatalf("isRauthyID(%q) = false; se esperaba true", value)
		}
	}
	invalid := []string{
		"",
		"6zvIxhQH5tk3b4QQVPBsTAn",
		"6zvIxhQH5tk3b4QQVPBsTAnC1",
		"6zvIxhQH5tk3b4QQVPBsTAn-",
		"6zvIxhQH5tk3b4QQVPBsTAn ",
		"11111111-1111-4111-8111-111111111111",
	}
	for _, value := range invalid {
		if isRauthyID(value) {
			t.Fatalf("isRauthyID(%q) = true; se esperaba false", value)
		}
	}
}

func TestIsLastAdminRemoval(t *testing.T) {
	tests := []struct {
		name             string
		targetActivo     bool
		targetTieneAdmin bool
		nuevoActivo      bool
		nuevoTieneAdmin  bool
		adminsActivos    int
		want             bool
	}{
		{name: "último admin se desactiva", targetActivo: true, targetTieneAdmin: true, nuevoActivo: false, nuevoTieneAdmin: true, adminsActivos: 1, want: true},
		{name: "último admin pierde el rol", targetActivo: true, targetTieneAdmin: true, nuevoActivo: true, nuevoTieneAdmin: false, adminsActivos: 1, want: true},
		{name: "último admin pierde todo", targetActivo: true, targetTieneAdmin: true, nuevoActivo: false, nuevoTieneAdmin: false, adminsActivos: 1, want: true},
		{name: "hay dos admins activos y se desactiva uno", targetActivo: true, targetTieneAdmin: true, nuevoActivo: false, nuevoTieneAdmin: true, adminsActivos: 2, want: false},
		{name: "el usuario sigue siendo admin activo", targetActivo: true, targetTieneAdmin: true, nuevoActivo: true, nuevoTieneAdmin: true, adminsActivos: 1, want: false},
		{name: "el usuario no era admin", targetActivo: true, targetTieneAdmin: false, nuevoActivo: false, nuevoTieneAdmin: false, adminsActivos: 1, want: false},
		{name: "el usuario ya estaba inactivo", targetActivo: false, targetTieneAdmin: true, nuevoActivo: false, nuevoTieneAdmin: true, adminsActivos: 1, want: false},
		{name: "no hay administradores contabilizados", targetActivo: true, targetTieneAdmin: true, nuevoActivo: false, nuevoTieneAdmin: true, adminsActivos: 0, want: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := isLastAdminRemoval(tc.targetActivo, tc.targetTieneAdmin, tc.nuevoActivo, tc.nuevoTieneAdmin, tc.adminsActivos)
			if got != tc.want {
				t.Fatalf("isLastAdminRemoval(...) = %v; se esperaba %v", got, tc.want)
			}
		})
	}
}

func TestPermisosReservadosDelAdministrador(t *testing.T) {
	if !hasAllAdminPermissions([]string{"usuarios.gestionar", "roles.gestionar", "dashboard.ver"}) {
		t.Fatal("el administrador con ambos permisos debe ser válido")
	}
	if hasAllAdminPermissions([]string{"usuarios.gestionar"}) {
		t.Fatal("el administrador sin roles.gestionar debe rechazarse")
	}
	if !hasAnyReservedPermission([]string{"dashboard.ver", "roles.gestionar"}) {
		t.Fatal("se esperaba detectar el permiso reservado")
	}
	if hasAnyReservedPermission([]string{"dashboard.ver", "equipos.ver"}) {
		t.Fatal("no hay permisos reservados en la lista")
	}
}

func TestIdentityHasPermissionEsFailClosed(t *testing.T) {
	var nilIdentity *Identity
	if nilIdentity.HasPermission("usuarios.gestionar") {
		t.Fatal("una identidad nula no debe tener permisos")
	}
	identity := &Identity{permissionSet: map[string]struct{}{"dashboard.ver": {}}}
	if !identity.HasPermission("dashboard.ver") {
		t.Fatal("se esperaba el permiso concedido")
	}
	if identity.HasPermission("usuarios.gestionar") {
		t.Fatal("no debe conceder permisos ausentes")
	}
}

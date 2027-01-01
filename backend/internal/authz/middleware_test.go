package authz

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	platformauth "scisie/backend/internal/platform/auth"
)

const (
	testIssuer   = "http://localhost:8100/auth/v1/"
	testAudience = "scisie-frontend"
	testUserSub  = "11111111-1111-4111-8111-111111111111"
)

type authzTestSigner struct {
	kid     string
	private *rsa.PrivateKey
}

func newAuthzTestValidator(t *testing.T) (*platformauth.Validator, authzTestSigner) {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("no se pudo generar la clave RSA: %v", err)
	}

	kid := "rsa-authz-test"
	jwks := map[string]any{
		"keys": []map[string]any{{
			"kty": "RSA",
			"kid": kid,
			"alg": "RS256",
			"use": "sig",
			"n":   base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
			"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
		}},
	}
	jwksJSON, err := json.Marshal(jwks)
	if err != nil {
		t.Fatalf("no se pudo serializar el JWKS de prueba: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(jwksJSON)
	}))
	t.Cleanup(server.Close)

	validator, err := platformauth.NewValidator(platformauth.Config{
		Issuer:     testIssuer,
		JWKSURL:    server.URL,
		Audience:   testAudience,
		HTTPClient: server.Client(),
	})
	if err != nil {
		t.Fatalf("no se pudo crear el validador: %v", err)
	}

	return validator, authzTestSigner{kid: kid, private: key}
}

func authzTestClaims(now time.Time) platformauth.Claims {
	return platformauth.Claims{
		Typ:   "Bearer",
		Email: "admin@scisie.local",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    testIssuer,
			Subject:   testUserSub,
			Audience:  jwt.ClaimStrings{testAudience},
			ExpiresAt: jwt.NewNumericDate(now.Add(5 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(now.Add(-time.Minute)),
			NotBefore: jwt.NewNumericDate(now.Add(-time.Minute)),
		},
	}
}

func (s authzTestSigner) token(t *testing.T, claims platformauth.Claims) string {
	t.Helper()

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = s.kid
	token.Header["typ"] = "at+jwt"
	signed, err := token.SignedString(s.private)
	if err != nil {
		t.Fatalf("no se pudo firmar el token de prueba: %v", err)
	}
	return signed
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// fakeAuthzService permite probar middleware y handlers sin PostgreSQL ni
// Rauthy. Solo se rellenan los campos que usa cada prueba.
type fakeAuthzService struct {
	identity        *Identity
	authenticate    func(ctx context.Context, sub, email string) (*Identity, error)
	authErr         error
	users           []User
	roles           []Role
	permissions     []Permission
	createdUser     *User
	createdRole     *Role
	updatedUser     *User
	updatedRole     *Role
	updatedAvatar   *Avatar
	avatarMeta      *Avatar
	avatarData      []byte
	avatarErr       error
	avatarActor     string
	avatarTarget    string
	avatarInput     []byte
	avatarGetTarget string
	directoryUsers  []DirectoryUser
	directoryUser   *DirectoryUser
	directoryRoles  []DirectoryRole
	err             error
}

func (f *fakeAuthzService) Authenticate(ctx context.Context, sub, email string) (*Identity, error) {
	if f.authenticate != nil {
		return f.authenticate(ctx, sub, email)
	}
	if f.authErr != nil {
		return nil, f.authErr
	}
	if f.identity != nil {
		return f.identity, nil
	}
	return &Identity{Sub: sub, Email: email, Nombre: "Admin", Estado: EstadoActivo, Roles: []RoleRef{}, Permisos: []string{}, permissionSet: map[string]struct{}{}}, nil
}

func (f *fakeAuthzService) ListUsers(context.Context) ([]User, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.users, nil
}

func (f *fakeAuthzService) CreateUser(context.Context, string, CreateUserInput) (*User, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.createdUser, nil
}

func (f *fakeAuthzService) UpdateUser(context.Context, string, string, UpdateUserInput) (*User, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.updatedUser, nil
}

func (f *fakeAuthzService) ListRoles(context.Context) ([]Role, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.roles, nil
}

func (f *fakeAuthzService) CreateRole(context.Context, RoleInput) (*Role, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.createdRole, nil
}

func (f *fakeAuthzService) UpdateRole(context.Context, string, RoleInput) (*Role, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.updatedRole, nil
}

func (f *fakeAuthzService) ListPermissions(context.Context) ([]Permission, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.permissions, nil
}

func (f *fakeAuthzService) UpdateAvatar(_ context.Context, actorSub, targetSub string, data []byte) (*Avatar, error) {
	f.avatarActor = actorSub
	f.avatarTarget = targetSub
	f.avatarInput = append([]byte(nil), data...)
	if f.err != nil {
		return nil, f.err
	}
	if f.avatarErr != nil {
		return nil, f.avatarErr
	}
	if f.updatedAvatar != nil {
		return f.updatedAvatar, nil
	}
	return &Avatar{
		Mime:        "image/png",
		TamanoBytes: len(data),
		Sha256:      strings.Repeat("a", 64),
	}, nil
}

func (f *fakeAuthzService) ListDirectoryUsers(context.Context, string, string) ([]DirectoryUser, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.directoryUsers, nil
}

func (f *fakeAuthzService) GetDirectoryUser(_ context.Context, sub string) (*DirectoryUser, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.directoryUser == nil || f.directoryUser.Sub != sub {
		return nil, ErrNotFound
	}
	return f.directoryUser, nil
}

func (f *fakeAuthzService) ListDirectoryRoles(context.Context) ([]DirectoryRole, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.directoryRoles, nil
}

func (f *fakeAuthzService) GetAvatar(_ context.Context, targetSub string) (*Avatar, []byte, error) {
	f.avatarGetTarget = targetSub
	if f.err != nil {
		return nil, nil, f.err
	}
	if f.avatarErr != nil {
		return nil, nil, f.avatarErr
	}
	if f.avatarData == nil {
		return nil, nil, ErrAvatarNotFound
	}
	meta := f.avatarMeta
	if meta == nil {
		meta = &Avatar{Mime: "image/png", TamanoBytes: len(f.avatarData), Sha256: strings.Repeat("b", 64)}
	}
	return meta, f.avatarData, nil
}

func adminIdentity() *Identity {
	identity := &Identity{
		Sub:      testUserSub,
		Email:    "admin@scisie.local",
		Nombre:   "Administrador",
		Estado:   EstadoActivo,
		Roles:    []RoleRef{{ID: "22222222-2222-4222-8222-222222222222", Nombre: "administrador", Activo: true}},
		Permisos: []string{"usuarios.gestionar", "roles.gestionar"},
	}
	identity.permissionSet = map[string]struct{}{"usuarios.gestionar": {}, "roles.gestionar": {}}
	return identity
}

func nonAdminIdentity() *Identity {
	identity := &Identity{
		Sub:      "33333333-3333-4333-8333-333333333333",
		Email:    "operador@scisie.local",
		Nombre:   "Operador",
		Estado:   EstadoActivo,
		Roles:    []RoleRef{{ID: "44444444-4444-4444-8444-444444444444", Nombre: "operador", Activo: true}},
		Permisos: []string{"equipos.ver"},
	}
	identity.permissionSet = map[string]struct{}{"equipos.ver": {}}
	return identity
}

func TestAuthMiddlewareRechazaPeticionesInvalidas(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validator, signer := newAuthzTestValidator(t)
	now := time.Now()

	expired := authzTestClaims(now)
	expired.ExpiresAt = jwt.NewNumericDate(now.Add(-2 * time.Minute))
	expired.IssuedAt = jwt.NewNumericDate(now.Add(-5 * time.Minute))

	otherAudience := authzTestClaims(now)
	otherAudience.Audience = jwt.ClaimStrings{"otra-aplicacion"}

	idToken := authzTestClaims(now)
	idToken.Typ = "Id"

	tests := []struct {
		name      string
		header    string
		validator *platformauth.Validator
		wantError string
	}{
		{
			name:      "sin header",
			header:    "",
			validator: validator,
			wantError: "header Authorization requerido",
		},
		{
			name:      "esquema distinto de Bearer",
			header:    "Basic dXNlcjpwYXNz",
			validator: validator,
			wantError: "formato de Authorization inválido",
		},
		{
			name:      "solo Bearer sin token",
			header:    "Bearer",
			validator: validator,
			wantError: "formato de Authorization inválido",
		},
		{
			name:      "Bearer con espacios y sin token",
			header:    "Bearer    ",
			validator: validator,
			wantError: "formato de Authorization inválido",
		},
		{
			name:      "token con formato inválido",
			header:    "Bearer no-es-un-jwt",
			validator: validator,
			wantError: "token inválido o expirado",
		},
		{
			name:      "token expirado",
			header:    "Bearer " + signer.token(t, expired),
			validator: validator,
			wantError: "token inválido o expirado",
		},
		{
			name:      "audiencia incorrecta",
			header:    "Bearer " + signer.token(t, otherAudience),
			validator: validator,
			wantError: "token inválido o expirado",
		},
		{
			name:      "token de identidad en lugar de acceso",
			header:    "Bearer " + signer.token(t, idToken),
			validator: validator,
			wantError: "token inválido o expirado",
		},
		{
			name:      "validador no configurado",
			header:    "Bearer " + signer.token(t, authzTestClaims(now)),
			validator: nil,
			wantError: "token inválido o expirado",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			router.GET("/protegido", AuthMiddleware(tc.validator), func(c *gin.Context) {
				c.Status(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/protegido", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("estado = %d; se esperaba %d (cuerpo: %s)", rec.Code, http.StatusUnauthorized, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), tc.wantError) {
				t.Fatalf("cuerpo = %q; se esperaba que contuviera %q", rec.Body.String(), tc.wantError)
			}
		})
	}
}

func TestIdentityMiddlewareRechazaUsuarioInactivoAunqueElJWTSeaValido(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator, signer := newAuthzTestValidator(t)

	inactive := adminIdentity()
	inactive.Estado = EstadoInactivo
	service := &fakeAuthzService{identity: inactive}

	router := gin.New()
	router.GET("/protegido", AuthMiddleware(validator), IdentityMiddleware(service, testLogger()), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protegido", nil)
	req.Header.Set("Authorization", "Bearer "+signer.token(t, authzTestClaims(time.Now())))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("estado = %d; se esperaba 403 (cuerpo: %s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "usuario inactivo") {
		t.Fatalf("cuerpo = %q; se esperaba el mensaje de usuario inactivo", rec.Body.String())
	}
}

func TestIdentityMiddlewareFallaCerradoSiNoPuedeVerificar(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator, signer := newAuthzTestValidator(t)
	service := &fakeAuthzService{authErr: errors.New("base de datos caída")}

	router := gin.New()
	router.GET("/protegido", AuthMiddleware(validator), IdentityMiddleware(service, testLogger()), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protegido", nil)
	req.Header.Set("Authorization", "Bearer "+signer.token(t, authzTestClaims(time.Now())))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("estado = %d; se esperaba 503 (cuerpo: %s)", rec.Code, rec.Body.String())
	}
}

func TestIdentityMiddlewareRechazaIdentidadInvalidaCon401(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator, signer := newAuthzTestValidator(t)
	service := &fakeAuthzService{authErr: ErrInvalidIdentity}

	router := gin.New()
	router.GET("/protegido", AuthMiddleware(validator), IdentityMiddleware(service, testLogger()), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protegido", nil)
	req.Header.Set("Authorization", "Bearer "+signer.token(t, authzTestClaims(time.Now())))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("estado = %d; se esperaba 401 (cuerpo: %s)", rec.Code, rec.Body.String())
	}
}

func TestPermisosGranularesDevuelven403SinPermiso(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator, signer := newAuthzTestValidator(t)

	tests := []struct {
		name     string
		identity *Identity
		path     string
		method   string
		wantCode int
	}{
		{name: "operador no puede listar usuarios", identity: nonAdminIdentity(), path: "/usuarios", method: http.MethodGet, wantCode: http.StatusForbidden},
		{name: "operador no puede crear roles", identity: nonAdminIdentity(), path: "/roles", method: http.MethodPost, wantCode: http.StatusForbidden},
		{name: "operador no puede listar permisos", identity: nonAdminIdentity(), path: "/permisos", method: http.MethodGet, wantCode: http.StatusForbidden},
		{name: "administrador lista usuarios", identity: adminIdentity(), path: "/usuarios", method: http.MethodGet, wantCode: http.StatusOK},
		{name: "administrador lista permisos", identity: adminIdentity(), path: "/permisos", method: http.MethodGet, wantCode: http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service := &fakeAuthzService{identity: tc.identity, users: []User{}, permissions: []Permission{}}
			router := gin.New()
			RegisterRoutes(router, validator, service, testLogger())

			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader("{}"))
			req.Header.Set("Authorization", "Bearer "+signer.token(t, authzTestClaims(time.Now())))
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("estado = %d; se esperaba %d (cuerpo: %s)", rec.Code, tc.wantCode, rec.Body.String())
			}
		})
	}
}

func TestLastAdminDevuelve409ConMensajeDeNegocio(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator, signer := newAuthzTestValidator(t)
	service := &fakeAuthzService{identity: adminIdentity(), err: ErrLastAdmin}
	router := gin.New()
	RegisterRoutes(router, validator, service, testLogger())

	body := `{"email":"admin@scisie.local","nombre":"Admin","roles":["22222222-2222-4222-8222-222222222222"],"activo":false}`
	req := httptest.NewRequest(http.MethodPut, "/usuarios/"+testUserSub, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+signer.token(t, authzTestClaims(time.Now())))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("estado = %d; se esperaba 409 (cuerpo: %s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "último administrador activo") {
		t.Fatalf("cuerpo = %q; se esperaba el error de negocio de RF-40", rec.Body.String())
	}
}

func TestAuthMeConTokenValido(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validator, signer := newAuthzTestValidator(t)
	service := &fakeAuthzService{identity: adminIdentity()}
	router := gin.New()
	RegisterRoutes(router, validator, service, testLogger())

	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+signer.token(t, authzTestClaims(time.Now())))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("estado = %d; se esperaba %d (cuerpo: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}

	var body struct {
		Sub      string    `json:"sub"`
		Email    string    `json:"email"`
		Nombre   string    `json:"nombre"`
		Estado   string    `json:"estado"`
		Roles    []RoleRef `json:"roles"`
		Permisos []string  `json:"permisos"`
		Message  string    `json:"message"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("respuesta JSON inválida: %v", err)
	}
	if body.Sub != testUserSub {
		t.Fatalf("sub = %q; se esperaba %q", body.Sub, testUserSub)
	}
	if body.Email != "admin@scisie.local" {
		t.Fatalf("email = %q; se esperaba %q", body.Email, "admin@scisie.local")
	}
	if body.Nombre != "Administrador" || body.Estado != EstadoActivo {
		t.Fatalf("perfil = %q/%q", body.Nombre, body.Estado)
	}
	if len(body.Roles) != 1 || body.Roles[0].Nombre != "administrador" {
		t.Fatalf("roles = %+v", body.Roles)
	}
	if len(body.Permisos) != 2 {
		t.Fatalf("permisos = %+v", body.Permisos)
	}
}

func TestAuthMeRechazaSinToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validator, _ := newAuthzTestValidator(t)
	router := gin.New()
	RegisterRoutes(router, validator, &fakeAuthzService{identity: adminIdentity()}, testLogger())

	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("estado = %d; se esperaba %d (cuerpo: %s)", rec.Code, http.StatusUnauthorized, rec.Body.String())
	}
}

func TestAuthMeRechazaTokenNoVerificado(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validator, _ := newAuthzTestValidator(t)
	router := gin.New()
	RegisterRoutes(router, validator, &fakeAuthzService{identity: adminIdentity()}, testLogger())

	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	req.Header.Set("Authorization", "Bearer eyJhbGciOiJub25lIn0.eyJzdWIiOiJhZG1pbiJ9.firma")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("estado = %d; se esperaba %d (cuerpo: %s)", rec.Code, http.StatusUnauthorized, rec.Body.String())
	}
}

func TestHealth(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validator, _ := newAuthzTestValidator(t)
	router := gin.New()
	RegisterRoutes(router, validator, nil, testLogger())

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("estado = %d; se esperaba %d (cuerpo: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
}

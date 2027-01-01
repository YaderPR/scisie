package core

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
	platformauthz "scisie/backend/internal/platform/authz"
)

const (
	coreTestIssuer   = "http://localhost:8100/auth/v1/"
	coreTestAudience = "scisie-frontend"
	coreTestSub      = "6zvIxhQH5tk3b4QQVPBsTAnC"
)

type coreTestSigner struct {
	kid     string
	private *rsa.PrivateKey
}

func newCoreTestValidator(t *testing.T) (*platformauth.Validator, coreTestSigner) {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("no se pudo generar la clave RSA: %v", err)
	}

	kid := "rsa-core-test"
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
		Issuer:     coreTestIssuer,
		JWKSURL:    server.URL,
		Audience:   coreTestAudience,
		HTTPClient: server.Client(),
	})
	if err != nil {
		t.Fatalf("no se pudo crear el validador: %v", err)
	}
	return validator, coreTestSigner{kid: kid, private: key}
}

func (s coreTestSigner) token(t *testing.T, now time.Time) string {
	t.Helper()
	claims := platformauth.Claims{
		Typ:   "Bearer",
		Email: "admin@scisie.local",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    coreTestIssuer,
			Subject:   coreTestSub,
			Audience:  jwt.ClaimStrings{coreTestAudience},
			ExpiresAt: jwt.NewNumericDate(now.Add(5 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(now.Add(-time.Minute)),
			NotBefore: jwt.NewNumericDate(now.Add(-time.Minute)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = s.kid
	token.Header["typ"] = "at+jwt"
	signed, err := token.SignedString(s.private)
	if err != nil {
		t.Fatalf("no se pudo firmar el token de prueba: %v", err)
	}
	return signed
}

func coreTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

type fakeAuthorizer struct {
	identity  *platformauthz.Identity
	err       error
	lastToken string
	calls     int
}

func (f *fakeAuthorizer) Check(_ context.Context, rawToken string) (*platformauthz.Identity, error) {
	f.calls++
	f.lastToken = rawToken
	if f.err != nil {
		return nil, f.err
	}
	if f.identity != nil {
		return f.identity, nil
	}
	return &platformauthz.Identity{Sub: coreTestSub, Estado: "activo", Permisos: []string{"catalogos.gestionar"}}, nil
}

func identityWith(permisos ...string) *platformauthz.Identity {
	return &platformauthz.Identity{
		Sub:      coreTestSub,
		Email:    "admin@scisie.local",
		Nombre:   "Admin",
		Estado:   "activo",
		Roles:    []platformauthz.RoleRef{{ID: "r1", Nombre: "administrador", Activo: true}},
		Permisos: permisos,
	}
}

type fakeCatalogService struct {
	listCategoriasFn     func(ctx context.Context) ([]Categoria, error)
	createCategoriaFn    func(ctx context.Context, input CategoriaInput) (*Categoria, error)
	updateCategoriaFn    func(ctx context.Context, id string, input CategoriaInput, activo bool) (*Categoria, error)
	listUbicacionesFn    func(ctx context.Context) ([]Ubicacion, error)
	createUbicacionFn    func(ctx context.Context, input UbicacionInput) (*Ubicacion, error)
	updateUbicacionFn    func(ctx context.Context, id string, input UbicacionInput, activo bool) (*Ubicacion, error)
	listDepartamentosFn  func(ctx context.Context) ([]Departamento, error)
	createDepartamentoFn func(ctx context.Context, input DepartamentoInput) (*Departamento, error)
	updateDepartamentoFn func(ctx context.Context, id string, input DepartamentoInput, activo bool) (*Departamento, error)
	listResponsablesFn   func(ctx context.Context) ([]Responsable, error)
	createResponsableFn  func(ctx context.Context, input ResponsableInput) (*Responsable, error)
	updateResponsableFn  func(ctx context.Context, id string, input ResponsableInput, activo bool) (*Responsable, error)
}

func (f *fakeCatalogService) ListCategorias(ctx context.Context) ([]Categoria, error) {
	if f.listCategoriasFn != nil {
		return f.listCategoriasFn(ctx)
	}
	return []Categoria{{ID: "cat-1", Nombre: "Laptop", Activo: true}}, nil
}

func (f *fakeCatalogService) CreateCategoria(ctx context.Context, input CategoriaInput) (*Categoria, error) {
	if f.createCategoriaFn != nil {
		return f.createCategoriaFn(ctx, input)
	}
	return &Categoria{ID: "cat-1", Nombre: input.Nombre, Descripcion: input.Descripcion, Activo: true}, nil
}

func (f *fakeCatalogService) UpdateCategoria(ctx context.Context, id string, input CategoriaInput, activo bool) (*Categoria, error) {
	if f.updateCategoriaFn != nil {
		return f.updateCategoriaFn(ctx, id, input, activo)
	}
	return &Categoria{ID: id, Nombre: input.Nombre, Descripcion: input.Descripcion, Activo: activo}, nil
}

func (f *fakeCatalogService) ListUbicaciones(ctx context.Context) ([]Ubicacion, error) {
	if f.listUbicacionesFn != nil {
		return f.listUbicacionesFn(ctx)
	}
	return []Ubicacion{{ID: "ubi-1", Nombre: "Sala 1", Edificio: "A", Activo: true}}, nil
}

func (f *fakeCatalogService) CreateUbicacion(ctx context.Context, input UbicacionInput) (*Ubicacion, error) {
	if f.createUbicacionFn != nil {
		return f.createUbicacionFn(ctx, input)
	}
	return &Ubicacion{ID: "ubi-1", Nombre: input.Nombre, Edificio: input.Edificio, Piso: input.Piso, Descripcion: input.Descripcion, Activo: true}, nil
}

func (f *fakeCatalogService) UpdateUbicacion(ctx context.Context, id string, input UbicacionInput, activo bool) (*Ubicacion, error) {
	if f.updateUbicacionFn != nil {
		return f.updateUbicacionFn(ctx, id, input, activo)
	}
	return &Ubicacion{ID: id, Nombre: input.Nombre, Edificio: input.Edificio, Piso: input.Piso, Descripcion: input.Descripcion, Activo: activo}, nil
}

func (f *fakeCatalogService) ListDepartamentos(ctx context.Context) ([]Departamento, error) {
	if f.listDepartamentosFn != nil {
		return f.listDepartamentosFn(ctx)
	}
	return []Departamento{{ID: "dep-1", Nombre: "TI", Activo: true}}, nil
}

func (f *fakeCatalogService) CreateDepartamento(ctx context.Context, input DepartamentoInput) (*Departamento, error) {
	if f.createDepartamentoFn != nil {
		return f.createDepartamentoFn(ctx, input)
	}
	return &Departamento{ID: "dep-1", Nombre: input.Nombre, Descripcion: input.Descripcion, Activo: true}, nil
}

func (f *fakeCatalogService) UpdateDepartamento(ctx context.Context, id string, input DepartamentoInput, activo bool) (*Departamento, error) {
	if f.updateDepartamentoFn != nil {
		return f.updateDepartamentoFn(ctx, id, input, activo)
	}
	return &Departamento{ID: id, Nombre: input.Nombre, Descripcion: input.Descripcion, Activo: activo}, nil
}

func (f *fakeCatalogService) ListResponsables(ctx context.Context) ([]Responsable, error) {
	if f.listResponsablesFn != nil {
		return f.listResponsablesFn(ctx)
	}
	return []Responsable{{ID: "res-1", NombreCompleto: "Ana Pérez", Cargo: "Técnica", DepartamentoID: "dep-1", DepartamentoNombre: "TI", Activo: true}}, nil
}

func (f *fakeCatalogService) CreateResponsable(ctx context.Context, input ResponsableInput) (*Responsable, error) {
	if f.createResponsableFn != nil {
		return f.createResponsableFn(ctx, input)
	}
	return &Responsable{ID: "res-1", NombreCompleto: input.NombreCompleto, Cargo: input.Cargo, DepartamentoID: input.DepartamentoID, Activo: true}, nil
}

func (f *fakeCatalogService) UpdateResponsable(ctx context.Context, id string, input ResponsableInput, activo bool) (*Responsable, error) {
	if f.updateResponsableFn != nil {
		return f.updateResponsableFn(ctx, id, input, activo)
	}
	return &Responsable{ID: id, NombreCompleto: input.NombreCompleto, Cargo: input.Cargo, DepartamentoID: input.DepartamentoID, Activo: activo}, nil
}

type coreTestEnv struct {
	validator  *platformauth.Validator
	signer     coreTestSigner
	authorizer *fakeAuthorizer
	service    *fakeCatalogService
	equipos    *fakeEquiposService
	dashboard  *fakeDashboardService
	router     *gin.Engine
}

func newCoreTestEnv(t *testing.T) *coreTestEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)
	validator, signer := newCoreTestValidator(t)
	env := &coreTestEnv{
		validator:  validator,
		signer:     signer,
		authorizer: &fakeAuthorizer{identity: identityWith("catalogos.gestionar")},
		service:    &fakeCatalogService{},
		equipos:    &fakeEquiposService{},
		dashboard:  &fakeDashboardService{},
	}
	env.router = gin.New()
	RegisterRoutes(env.router, validator, env.authorizer, env.service, env.equipos, env.dashboard, coreTestLogger())
	return env
}

func (e *coreTestEnv) request(t *testing.T, method, path, body string, token string) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return rec
}

func TestHealthEsPublico(t *testing.T) {
	env := newCoreTestEnv(t)
	rec := env.request(t, http.MethodGet, "/health", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("estado = %d; se esperaba 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"service":"core-api"`) {
		t.Fatalf("cuerpo = %s", rec.Body.String())
	}
}

func TestCatalogosExigenJWTYUsuarioActivo(t *testing.T) {
	env := newCoreTestEnv(t)

	rec := env.request(t, http.MethodGet, "/catalogos/categorias", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("sin token: estado = %d; se esperaba 401", rec.Code)
	}
	if env.authorizer.calls != 0 {
		t.Fatal("no se debía consultar authz-service sin token")
	}

	rec = env.request(t, http.MethodGet, "/catalogos/categorias", "", "token-no-jwt")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("token inválido: estado = %d; se esperaba 401", rec.Code)
	}

	token := env.signer.token(t, time.Now())

	env.authorizer.err = platformauthz.ErrUnauthorized
	if rec := env.request(t, http.MethodGet, "/catalogos/categorias", "", token); rec.Code != http.StatusUnauthorized {
		t.Fatalf("authz 401: estado = %d", rec.Code)
	}

	env.authorizer.err = platformauthz.ErrInactive
	rec = env.request(t, http.MethodGet, "/catalogos/categorias", "", token)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "usuario inactivo") {
		t.Fatalf("usuario inactivo: estado = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}

	env.authorizer.err = platformauthz.ErrUnavailable
	if rec := env.request(t, http.MethodGet, "/catalogos/categorias", "", token); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("authz caído: estado = %d; se esperaba 503", rec.Code)
	}

	env.authorizer.err = nil
	env.authorizer.identity = identityWith("catalogos.gestionar")
	rec = env.request(t, http.MethodGet, "/catalogos/categorias", "", token)
	if rec.Code != http.StatusOK {
		t.Fatalf("petición válida: estado = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}
	if env.authorizer.lastToken != token {
		t.Fatal("el autorizador debe recibir el mismo token Bearer de la petición")
	}
}

func TestCatalogosRespetanPermisos(t *testing.T) {
	env := newCoreTestEnv(t)
	token := env.signer.token(t, time.Now())

	// Solo equipos.ver: puede leer, no escribir.
	env.authorizer.identity = identityWith("equipos.ver")
	for _, path := range []string{
		"/catalogos/categorias",
		"/catalogos/ubicaciones",
		"/catalogos/departamentos",
		"/catalogos/responsables",
	} {
		if rec := env.request(t, http.MethodGet, path, "", token); rec.Code != http.StatusOK {
			t.Fatalf("GET %s con equipos.ver: estado = %d", path, rec.Code)
		}
	}
	rec := env.request(t, http.MethodPost, "/catalogos/categorias", `{"nombre":"Laptop"}`, token)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST con equipos.ver: estado = %d; se esperaba 403", rec.Code)
	}

	// Sin permisos: ni lectura.
	env.authorizer.identity = identityWith()
	if rec := env.request(t, http.MethodGet, "/catalogos/categorias", "", token); rec.Code != http.StatusForbidden {
		t.Fatalf("GET sin permisos: estado = %d; se esperaba 403", rec.Code)
	}

	// Con catalogos.gestionar: lectura y escritura.
	env.authorizer.identity = identityWith("catalogos.gestionar")
	if rec := env.request(t, http.MethodGet, "/catalogos/categorias", "", token); rec.Code != http.StatusOK {
		t.Fatalf("GET con catalogos.gestionar: estado = %d", rec.Code)
	}
}

func TestCatalogosListadosYAlta(t *testing.T) {
	env := newCoreTestEnv(t)
	token := env.signer.token(t, time.Now())

	expectedKeys := map[string]string{
		"/catalogos/categorias":    "categorias",
		"/catalogos/ubicaciones":   "ubicaciones",
		"/catalogos/departamentos": "departamentos",
		"/catalogos/responsables":  "responsables",
	}
	for path, key := range expectedKeys {
		rec := env.request(t, http.MethodGet, path, "", token)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: estado = %d", path, rec.Code)
		}
		var body map[string]json.RawMessage
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("GET %s: JSON inválido: %v", path, err)
		}
		if _, ok := body[key]; !ok {
			t.Fatalf("GET %s: falta la clave %q en %s", path, key, rec.Body.String())
		}
	}

	var gotInput CategoriaInput
	env.service.createCategoriaFn = func(_ context.Context, input CategoriaInput) (*Categoria, error) {
		gotInput = input
		return &Categoria{ID: "11111111-1111-4111-8111-111111111111", Nombre: input.Nombre, Descripcion: input.Descripcion, Activo: true}, nil
	}
	rec := env.request(t, http.MethodPost, "/catalogos/categorias", `{"nombre":"Monitor","descripcion":"Pantallas"}`, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST categoría: estado = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}
	if gotInput.Nombre != "Monitor" || gotInput.Descripcion != "Pantallas" {
		t.Fatalf("input recibido = %+v", gotInput)
	}

	var gotResponsable ResponsableInput
	env.service.createResponsableFn = func(_ context.Context, input ResponsableInput) (*Responsable, error) {
		gotResponsable = input
		return &Responsable{ID: "res-1", NombreCompleto: input.NombreCompleto, Cargo: input.Cargo, DepartamentoID: input.DepartamentoID, DepartamentoNombre: "TI", Activo: true}, nil
	}
	rec = env.request(t, http.MethodPost, "/catalogos/responsables",
		`{"nombre_completo":"Ana Pérez","cargo":"Técnica","departamento_id":"11111111-1111-4111-8111-111111111111"}`, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST responsable: estado = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}
	if gotResponsable.NombreCompleto != "Ana Pérez" || gotResponsable.DepartamentoID != "11111111-1111-4111-8111-111111111111" {
		t.Fatalf("responsable recibido = %+v", gotResponsable)
	}
}

func TestCatalogosActualizacionExigeActivoYValidaJSON(t *testing.T) {
	env := newCoreTestEnv(t)
	token := env.signer.token(t, time.Now())
	const path = "/catalogos/categorias/11111111-1111-4111-8111-111111111111"

	var gotID string
	var gotActivo bool
	var gotInput CategoriaInput
	env.service.updateCategoriaFn = func(_ context.Context, id string, input CategoriaInput, activo bool) (*Categoria, error) {
		gotID, gotInput, gotActivo = id, input, activo
		return &Categoria{ID: id, Nombre: input.Nombre, Descripcion: input.Descripcion, Activo: activo}, nil
	}

	rec := env.request(t, http.MethodPut, path, `{"nombre":"Laptop","descripcion":"","activo":false}`, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT categoría: estado = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}
	if gotID != "11111111-1111-4111-8111-111111111111" || gotActivo || gotInput.Nombre != "Laptop" {
		t.Fatalf("update recibido = id %q activo %v input %+v", gotID, gotActivo, gotInput)
	}

	if rec := env.request(t, http.MethodPut, path, `{"nombre":"Laptop"}`, token); rec.Code != http.StatusBadRequest {
		t.Fatalf("PUT sin activo: estado = %d; se esperaba 400", rec.Code)
	}
	if rec := env.request(t, http.MethodPut, path, `{"nombre":"Laptop","activo":true,"extra":1}`, token); rec.Code != http.StatusBadRequest {
		t.Fatalf("PUT con campo desconocido: estado = %d; se esperaba 400", rec.Code)
	}
	if rec := env.request(t, http.MethodPut, path, `{"nombre":"Laptop","activo":true}{"nombre":"Otro","activo":true}`, token); rec.Code != http.StatusBadRequest {
		t.Fatalf("PUT con dos objetos: estado = %d; se esperaba 400", rec.Code)
	}
	if rec := env.request(t, http.MethodPut, path, `no es json`, token); rec.Code != http.StatusBadRequest {
		t.Fatalf("PUT con JSON inválido: estado = %d; se esperaba 400", rec.Code)
	}
}

func TestCatalogosTraducenErroresDeNegocio(t *testing.T) {
	env := newCoreTestEnv(t)
	token := env.signer.token(t, time.Now())
	const id = "11111111-1111-4111-8111-111111111111"

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		setup      func()
		wantStatus int
		wantText   string
	}{
		{
			name:   "validación",
			method: http.MethodPost,
			path:   "/catalogos/categorias",
			body:   `{"nombre":""}`,
			setup: func() {
				env.service.createCategoriaFn = func(context.Context, CategoriaInput) (*Categoria, error) {
					return nil, invalid("El campo «nombre» es obligatorio")
				}
			},
			wantStatus: http.StatusBadRequest,
			wantText:   "El campo «nombre» es obligatorio",
		},
		{
			name:   "duplicado",
			method: http.MethodPost,
			path:   "/catalogos/departamentos",
			body:   `{"nombre":"TI"}`,
			setup: func() {
				env.service.createDepartamentoFn = func(context.Context, DepartamentoInput) (*Departamento, error) {
					return nil, ErrDepartamentoExists
				}
			},
			wantStatus: http.StatusConflict,
			wantText:   "ya existe un departamento con ese nombre",
		},
		{
			name:   "departamento inactivo",
			method: http.MethodPost,
			path:   "/catalogos/responsables",
			body:   `{"nombre_completo":"Ana","cargo":"Técnica","departamento_id":"` + id + `"}`,
			setup: func() {
				env.service.createResponsableFn = func(context.Context, ResponsableInput) (*Responsable, error) {
					return nil, ErrDepartamentoInactivo
				}
			},
			wantStatus: http.StatusBadRequest,
			wantText:   "está inactivo",
		},
		{
			name:   "no encontrado",
			method: http.MethodPut,
			path:   "/catalogos/ubicaciones/" + id,
			body:   `{"nombre":"Sala","edificio":"A","activo":true}`,
			setup: func() {
				env.service.updateUbicacionFn = func(context.Context, string, UbicacionInput, bool) (*Ubicacion, error) {
					return nil, ErrNotFound
				}
			},
			wantStatus: http.StatusNotFound,
			wantText:   "La ubicación no existe",
		},
		{
			name:   "error interno sin detalles",
			method: http.MethodGet,
			path:   "/catalogos/categorias",
			body:   "",
			setup: func() {
				env.service.listCategoriasFn = func(context.Context) ([]Categoria, error) {
					return nil, errors.New("detalle interno sensible")
				}
			},
			wantStatus: http.StatusInternalServerError,
			wantText:   "Error interno del servidor",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.setup()
			rec := env.request(t, tc.method, tc.path, tc.body, token)
			if rec.Code != tc.wantStatus {
				t.Fatalf("estado = %d; se esperaba %d (cuerpo: %s)", rec.Code, tc.wantStatus, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), tc.wantText) {
				t.Fatalf("cuerpo = %s; se esperaba %q", rec.Body.String(), tc.wantText)
			}
			if strings.Contains(rec.Body.String(), "detalle interno sensible") {
				t.Fatal("la respuesta no debe filtrar errores internos")
			}
		})
	}
}

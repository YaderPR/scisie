package authz

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"scisie/backend/internal/platform/internaltoken"
)

func TestInternalDirectoryEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &fakeAuthzService{
		directoryUsers: []DirectoryUser{{Sub: "u1", Nombre: "Uno", Email: "u1@scisie.local", Estado: EstadoActivo}},
		directoryUser:  &DirectoryUser{Sub: "u1", Nombre: "Uno", Email: "u1@scisie.local", Estado: EstadoActivo},
		directoryRoles: []DirectoryRole{{ID: "r1", Nombre: "administrador"}},
	}
	router := gin.New()
	RegisterInternalRoutes(router, service, "token-interno", nil)

	t.Run("sin token 401", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/internal/usuarios?estado=activo", nil)
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d; se esperaba 401", rec.Code)
		}
	})

	t.Run("lista usuarios con token", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/internal/usuarios?estado=activo&rol=administrador", nil)
		req.Header.Set(internaltoken.Header, "token-interno")
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d; body = %s", rec.Code, rec.Body.String())
		}
		var body struct {
			Usuarios []DirectoryUser `json:"usuarios"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("json inválido: %v", err)
		}
		if len(body.Usuarios) != 1 || body.Usuarios[0].Sub != "u1" {
			t.Fatalf("usuarios = %+v", body.Usuarios)
		}
	})

	t.Run("usuario individual", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/internal/usuarios/u1", nil)
		req.Header.Set(internaltoken.Header, "token-interno")
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("usuario inexistente 404", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/internal/usuarios/otro", nil)
		req.Header.Set(internaltoken.Header, "token-interno")
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d; se esperaba 404", rec.Code)
		}
	})

	t.Run("roles internos", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/internal/roles", nil)
		req.Header.Set(internaltoken.Header, "token-interno")
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d", rec.Code)
		}
		var body struct {
			Roles []DirectoryRole `json:"roles"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("json inválido: %v", err)
		}
		if len(body.Roles) != 1 || body.Roles[0].Nombre != "administrador" {
			t.Fatalf("roles = %+v", body.Roles)
		}
	})
}

func TestPublicDirectoryExposesOnlyMinimalFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &fakeAuthzService{
		directoryUsers: []DirectoryUser{{Sub: "u1", Nombre: "Uno", Email: "u1@scisie.local", Estado: EstadoActivo}},
	}
	h := &handler{service: service}
	router := gin.New()
	router.GET("/directorio/usuarios", h.listDirectorioUsuarios)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/directorio/usuarios", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var body struct {
		Usuarios []map[string]any `json:"usuarios"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	if len(body.Usuarios) != 1 {
		t.Fatalf("usuarios = %+v", body.Usuarios)
	}
	if _, exists := body.Usuarios[0]["estado"]; exists {
		t.Fatal("el directorio público no debe exponer el estado")
	}
	if _, exists := body.Usuarios[0]["permisos"]; exists {
		t.Fatal("el directorio público no debe exponer permisos")
	}
}

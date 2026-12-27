package authz

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAuthMiddlewareFailClosed(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		header     string
		wantStatus int
		wantError  string
	}{
		{
			name:       "sin header",
			header:     "",
			wantStatus: http.StatusUnauthorized,
			wantError:  "header Authorization requerido",
		},
		{
			name:       "esquema distinto de Bearer",
			header:     "Basic dXNlcjpwYXNz",
			wantStatus: http.StatusUnauthorized,
			wantError:  "formato de Authorization inválido",
		},
		{
			name:       "solo Bearer sin token",
			header:     "Bearer",
			wantStatus: http.StatusUnauthorized,
			wantError:  "formato de Authorization inválido",
		},
		{
			name:       "Bearer con espacios y sin token",
			header:     "Bearer    ",
			wantStatus: http.StatusUnauthorized,
			wantError:  "formato de Authorization inválido",
		},
		{
			name:       "Bearer en minúsculas no pasa con token sin validar",
			header:     "bearer abc.def.ghi",
			wantStatus: http.StatusUnauthorized,
			wantError:  "validación de JWT no implementada",
		},
		{
			name:       "token con apariencia de JWT es rechazado fail-closed",
			header:     "Bearer eyJhbGciOiJub25lIn0.eyJzdWIiOiJhZG1pbiJ9.firma",
			wantStatus: http.StatusUnauthorized,
			wantError:  "validación de JWT no implementada",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			router.GET("/protegido", AuthMiddleware(), func(c *gin.Context) {
				c.Status(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/protegido", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("estado = %d; se esperaba %d (cuerpo: %s)", rec.Code, tc.wantStatus, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), tc.wantError) {
				t.Fatalf("cuerpo = %q; se esperaba que contuviera %q", rec.Body.String(), tc.wantError)
			}
		})
	}
}

func TestAuthMeRechazaSinToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	RegisterRoutes(router)

	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("estado = %d; se esperaba %d (cuerpo: %s)", rec.Code, http.StatusUnauthorized, rec.Body.String())
	}
}

func TestAuthMeRechazaTokenNoVerificado(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	RegisterRoutes(router)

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
	router := gin.New()
	RegisterRoutes(router)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("estado = %d; se esperaba %d (cuerpo: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
}

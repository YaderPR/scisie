package internaltoken

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	newRouter := func(expected string) *gin.Engine {
		router := gin.New()
		router.GET("/interno", Middleware(expected, nil), func(c *gin.Context) {
			c.Status(http.StatusNoContent)
		})
		return router
	}

	t.Run("token correcto", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/interno", nil)
		req.Header.Set(Header, "token-secreto")
		rec := httptest.NewRecorder()
		newRouter("token-secreto").ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d; se esperaba 204", rec.Code)
		}
	})

	t.Run("token incorrecto o ausente", func(t *testing.T) {
		for _, value := range []string{"", "otro-token"} {
			req := httptest.NewRequest(http.MethodGet, "/interno", nil)
			if value != "" {
				req.Header.Set(Header, value)
			}
			rec := httptest.NewRecorder()
			newRouter("token-secreto").ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("token %q: status = %d; se esperaba 401", value, rec.Code)
			}
		}
	})

	t.Run("servidor sin token falla cerrado", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/interno", nil)
		req.Header.Set(Header, "cualquiera")
		rec := httptest.NewRecorder()
		newRouter("").ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d; se esperaba 401", rec.Code)
		}
	})
}

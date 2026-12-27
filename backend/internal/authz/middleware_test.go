package authz

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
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
			Subject:   "usuario-admin",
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

func TestAuthMeConTokenValido(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validator, signer := newAuthzTestValidator(t)
	router := gin.New()
	RegisterRoutes(router, validator)

	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+signer.token(t, authzTestClaims(time.Now())))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("estado = %d; se esperaba %d (cuerpo: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("respuesta JSON inválida: %v", err)
	}
	if body["sub"] != "usuario-admin" {
		t.Fatalf("sub = %q; se esperaba %q", body["sub"], "usuario-admin")
	}
	if body["email"] != "admin@scisie.local" {
		t.Fatalf("email = %q; se esperaba %q", body["email"], "admin@scisie.local")
	}
}

func TestAuthMeRechazaSinToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validator, _ := newAuthzTestValidator(t)
	router := gin.New()
	RegisterRoutes(router, validator)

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
	RegisterRoutes(router, validator)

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
	RegisterRoutes(router, validator)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("estado = %d; se esperaba %d (cuerpo: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
}

package auth

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	testIssuer   = "http://localhost:8100/auth/v1/"
	testAudience = "scisie-frontend"
)

type testSigner struct {
	kid     string
	alg     string
	private any
	method  jwt.SigningMethod
	jwk     map[string]any
}

func newTestRSASigner(t *testing.T, kid, alg string) testSigner {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("no se pudo generar la clave RSA: %v", err)
	}

	method := jwt.GetSigningMethod(alg)
	if method == nil {
		t.Fatalf("algoritmo de firma desconocido: %s", alg)
	}

	return testSigner{
		kid:     kid,
		alg:     alg,
		private: key,
		method:  method,
		jwk: map[string]any{
			"kty": "RSA",
			"kid": kid,
			"alg": alg,
			"use": "sig",
			"n":   base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
			"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
		},
	}
}

func newTestEd25519Signer(t *testing.T, kid string) testSigner {
	t.Helper()

	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("no se pudo generar la clave Ed25519: %v", err)
	}

	return testSigner{
		kid:     kid,
		alg:     "EdDSA",
		private: privateKey,
		method:  jwt.GetSigningMethod("EdDSA"),
		jwk: map[string]any{
			"kty": "OKP",
			"kid": kid,
			"alg": "EdDSA",
			"use": "sig",
			"crv": "Ed25519",
			"x":   base64.RawURLEncoding.EncodeToString(publicKey),
		},
	}
}

type testJWKSServer struct {
	mu       sync.Mutex
	keys     []map[string]any
	requests int
	status   int
	rawBody  string
	server   *httptest.Server
}

func newTestJWKSServer(t *testing.T, signers ...testSigner) *testJWKSServer {
	t.Helper()

	s := &testJWKSServer{status: http.StatusOK}
	for _, signer := range signers {
		s.keys = append(s.keys, signer.jwk)
	}

	s.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		s.mu.Lock()
		s.requests++
		status := s.status
		raw := s.rawBody
		keys := append([]map[string]any(nil), s.keys...)
		s.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if raw != "" {
			_, _ = w.Write([]byte(raw))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": keys})
	}))
	t.Cleanup(s.server.Close)
	return s
}

func (s *testJWKSServer) setKeys(signers ...testSigner) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.keys = s.keys[:0]
	for _, signer := range signers {
		s.keys = append(s.keys, signer.jwk)
	}
}

func (s *testJWKSServer) setResponse(status int, rawBody string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status = status
	s.rawBody = rawBody
}

func (s *testJWKSServer) requestCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.requests
}

func newTestValidator(t *testing.T, server *testJWKSServer, cacheTTL time.Duration) *Validator {
	t.Helper()

	validator, err := NewValidator(Config{
		Issuer:     testIssuer,
		JWKSURL:    server.server.URL,
		Audience:   testAudience,
		HTTPClient: server.server.Client(),
		CacheTTL:   cacheTTL,
	})
	if err != nil {
		t.Fatalf("no se pudo crear el validador: %v", err)
	}
	return validator
}

func validAccessClaims(now time.Time) Claims {
	return Claims{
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

func signTestToken(t *testing.T, signer testSigner, claims Claims) string {
	t.Helper()

	token := jwt.NewWithClaims(signer.method, claims)
	token.Header["kid"] = signer.kid
	token.Header["typ"] = "at+jwt"

	signed, err := token.SignedString(signer.private)
	if err != nil {
		t.Fatalf("no se pudo firmar el token de prueba: %v", err)
	}
	return signed
}

func TestValidateAcceptsSignedAccessTokens(t *testing.T) {
	rsaSigner := newTestRSASigner(t, "rsa-1", "RS256")
	edSigner := newTestEd25519Signer(t, "ed-1")
	server := newTestJWKSServer(t, rsaSigner, edSigner)
	validator := newTestValidator(t, server, 0)
	now := time.Now()

	tests := []struct {
		name   string
		signer testSigner
	}{
		{name: "RSA RS256", signer: rsaSigner},
		{name: "Ed25519 EdDSA", signer: edSigner},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw := signTestToken(t, tc.signer, validAccessClaims(now))

			claims, err := validator.Validate(context.Background(), raw)
			if err != nil {
				t.Fatalf("Validate() devolvió error: %v", err)
			}
			if claims.Subject != "usuario-admin" {
				t.Fatalf("sub = %q; se esperaba %q", claims.Subject, "usuario-admin")
			}
			if claims.Email != "admin@scisie.local" {
				t.Fatalf("email = %q; se esperaba %q", claims.Email, "admin@scisie.local")
			}
			if claims.Typ != "Bearer" {
				t.Fatalf("typ = %q; se esperaba Bearer", claims.Typ)
			}
		})
	}
}

func TestValidateAcceptsAudienceAsArray(t *testing.T) {
	signer := newTestRSASigner(t, "rsa-1", "RS256")
	server := newTestJWKSServer(t, signer)
	validator := newTestValidator(t, server, 0)

	claims := validAccessClaims(time.Now())
	claims.Audience = jwt.ClaimStrings{"otro-servicio", testAudience}
	raw := signTestToken(t, signer, claims)

	if _, err := validator.Validate(context.Background(), raw); err != nil {
		t.Fatalf("Validate() rechazó un aud en arreglo que contiene la audiencia esperada: %v", err)
	}
}

func TestValidateRejectsInvalidTokens(t *testing.T) {
	rsaSigner := newTestRSASigner(t, "rsa-1", "RS256")
	edSigner := newTestEd25519Signer(t, "ed-1")
	server := newTestJWKSServer(t, rsaSigner, edSigner)
	validator := newTestValidator(t, server, 0)

	now := time.Now()
	validRaw := signTestToken(t, rsaSigner, validAccessClaims(now))
	parts := strings.Split(validRaw, ".")
	if len(parts) != 3 {
		t.Fatal("el token de prueba no tiene tres segmentos")
	}

	tests := []struct {
		name  string
		token func(t *testing.T) string
	}{
		{
			name: "emisor incorrecto",
			token: func(t *testing.T) string {
				claims := validAccessClaims(now)
				claims.Issuer = "http://localhost:8100/auth/v1"
				return signTestToken(t, rsaSigner, claims)
			},
		},
		{
			name: "audiencia incorrecta",
			token: func(t *testing.T) string {
				claims := validAccessClaims(now)
				claims.Audience = jwt.ClaimStrings{"otra-aplicacion"}
				return signTestToken(t, rsaSigner, claims)
			},
		},
		{
			name: "token expirado",
			token: func(t *testing.T) string {
				claims := validAccessClaims(now)
				claims.ExpiresAt = jwt.NewNumericDate(now.Add(-2 * time.Minute))
				claims.IssuedAt = jwt.NewNumericDate(now.Add(-5 * time.Minute))
				return signTestToken(t, rsaSigner, claims)
			},
		},
		{
			name: "token aún no vigente",
			token: func(t *testing.T) string {
				claims := validAccessClaims(now)
				claims.NotBefore = jwt.NewNumericDate(now.Add(2 * time.Minute))
				return signTestToken(t, rsaSigner, claims)
			},
		},
		{
			name: "emitido en el futuro",
			token: func(t *testing.T) string {
				claims := validAccessClaims(now)
				claims.IssuedAt = jwt.NewNumericDate(now.Add(2 * time.Minute))
				return signTestToken(t, rsaSigner, claims)
			},
		},
		{
			name: "sin exp",
			token: func(t *testing.T) string {
				claims := validAccessClaims(now)
				claims.ExpiresAt = nil
				return signTestToken(t, rsaSigner, claims)
			},
		},
		{
			name: "sin sub",
			token: func(t *testing.T) string {
				claims := validAccessClaims(now)
				claims.Subject = ""
				return signTestToken(t, rsaSigner, claims)
			},
		},
		{
			name: "typ distinto de Bearer",
			token: func(t *testing.T) string {
				claims := validAccessClaims(now)
				claims.Typ = "Id"
				return signTestToken(t, rsaSigner, claims)
			},
		},
		{
			name: "sin kid en la cabecera",
			token: func(t *testing.T) string {
				claims := validAccessClaims(now)
				token := jwt.NewWithClaims(rsaSigner.method, claims)
				token.Header["typ"] = "at+jwt"
				raw, err := token.SignedString(rsaSigner.private)
				if err != nil {
					t.Fatalf("no se pudo firmar el token: %v", err)
				}
				return raw
			},
		},
		{
			name: "kid desconocido",
			token: func(t *testing.T) string {
				otro := newTestRSASigner(t, "desconocido", "RS256")
				return signTestToken(t, otro, validAccessClaims(now))
			},
		},
		{
			name: "firma alterada",
			token: func(t *testing.T) string {
				corrupta := append([]string(nil), parts...)
				corrupta[2] = corrupta[2] + "x"
				return strings.Join(corrupta, ".")
			},
		},
		{
			name: "algoritmo no coincide con la clave del kid",
			token: func(t *testing.T) string {
				// Se firma con RSA (RS256) pero se indica el kid de la clave Ed25519.
				token := jwt.NewWithClaims(rsaSigner.method, validAccessClaims(now))
				token.Header["kid"] = edSigner.kid
				token.Header["typ"] = "at+jwt"
				raw, err := token.SignedString(rsaSigner.private)
				if err != nil {
					t.Fatalf("no se pudo firmar el token: %v", err)
				}
				return raw
			},
		},
		{
			name: "HS256 no permitido",
			token: func(t *testing.T) string {
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, validAccessClaims(now))
				token.Header["kid"] = rsaSigner.kid
				token.Header["typ"] = "at+jwt"
				raw, err := token.SignedString([]byte("secreto-de-prueba"))
				if err != nil {
					t.Fatalf("no se pudo firmar el token: %v", err)
				}
				return raw
			},
		},
		{
			name: "alg none",
			token: func(t *testing.T) string {
				header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","kid":"rsa-1","typ":"at+jwt"}`))
				payload := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"usuario-admin","iss":"` + testIssuer + `","aud":"` + testAudience + `","exp":9999999999,"iat":1,"nbf":1,"typ":"Bearer"}`))
				return header + "." + payload + "."
			},
		},
		{
			name: "token vacío",
			token: func(t *testing.T) string {
				return "   "
			},
		},
		{
			name: "formato inválido",
			token: func(t *testing.T) string {
				return "no-es-un-jwt"
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := validator.Validate(context.Background(), tc.token(t)); err == nil {
				t.Fatal("Validate() aceptó un token que debía rechazar")
			}
		})
	}
}

func TestValidateRefreshesJWKSOnUnknownKid(t *testing.T) {
	first := newTestRSASigner(t, "rsa-1", "RS256")
	second := newTestRSASigner(t, "rsa-2", "RS256")
	server := newTestJWKSServer(t, first)
	validator := newTestValidator(t, server, 5*time.Minute)
	now := time.Now()

	if _, err := validator.Validate(context.Background(), signTestToken(t, first, validAccessClaims(now))); err != nil {
		t.Fatalf("no se pudo validar el primer token: %v", err)
	}
	if got := server.requestCount(); got != 1 {
		t.Fatalf("peticiones JWKS = %d; se esperaba 1", got)
	}

	server.setKeys(second)
	secondToken := signTestToken(t, second, validAccessClaims(now))
	if _, err := validator.Validate(context.Background(), secondToken); err != nil {
		t.Fatalf("no se validó el token tras rotar la clave: %v", err)
	}
	if got := server.requestCount(); got != 2 {
		t.Fatalf("peticiones JWKS tras rotación = %d; se esperaba 2", got)
	}

	// La clave nueva queda en caché: no se vuelve a descargar el JWKS.
	if _, err := validator.Validate(context.Background(), secondToken); err != nil {
		t.Fatalf("no se validó el token con la clave en caché: %v", err)
	}
	if got := server.requestCount(); got != 2 {
		t.Fatalf("peticiones JWKS con caché caliente = %d; se esperaba 2", got)
	}

	// Una clave retirada deja de ser válida tras el refresco.
	if _, err := validator.Validate(context.Background(), signTestToken(t, first, validAccessClaims(now))); err == nil {
		t.Fatal("se aceptó un token firmado con una clave retirada del JWKS")
	}
	if got := server.requestCount(); got != 3 {
		t.Fatalf("peticiones JWKS tras retirar la clave = %d; se esperaba 3", got)
	}
}

func TestValidateRefreshesJWKSAfterCacheTTL(t *testing.T) {
	signer := newTestRSASigner(t, "rsa-1", "RS256")
	server := newTestJWKSServer(t, signer)
	validator := newTestValidator(t, server, 20*time.Millisecond)
	raw := signTestToken(t, signer, validAccessClaims(time.Now()))

	if _, err := validator.Validate(context.Background(), raw); err != nil {
		t.Fatalf("primera validación falló: %v", err)
	}
	if got := server.requestCount(); got != 1 {
		t.Fatalf("peticiones JWKS = %d; se esperaba 1", got)
	}

	time.Sleep(40 * time.Millisecond)

	if _, err := validator.Validate(context.Background(), raw); err != nil {
		t.Fatalf("validación tras expirar la caché falló: %v", err)
	}
	if got := server.requestCount(); got != 2 {
		t.Fatalf("peticiones JWKS tras expirar la caché = %d; se esperaba 2", got)
	}
}

func TestValidateFailsClosedWhenJWKSUnavailable(t *testing.T) {
	signer := newTestRSASigner(t, "rsa-1", "RS256")
	server := newTestJWKSServer(t, signer)
	validator := newTestValidator(t, server, 0)

	server.setResponse(http.StatusInternalServerError, `{"error":"fallo"}`)
	raw := signTestToken(t, signer, validAccessClaims(time.Now()))

	if _, err := validator.Validate(context.Background(), raw); err == nil {
		t.Fatal("Validate() aceptó un token cuando el JWKS devolvió 500")
	}
}

func TestValidateRejectsInvalidJWKS(t *testing.T) {
	strong := newTestRSASigner(t, "rsa-1", "RS256")
	weakKey, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatalf("no se pudo generar la clave RSA débil: %v", err)
	}
	weak := testSigner{
		kid:     "rsa-debil",
		alg:     "RS256",
		private: weakKey,
		method:  jwt.GetSigningMethod("RS256"),
		jwk: map[string]any{
			"kty": "RSA",
			"kid": "rsa-debil",
			"alg": "RS256",
			"use": "sig",
			"n":   base64.RawURLEncoding.EncodeToString(weakKey.N.Bytes()),
			"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(weakKey.E)).Bytes()),
		},
	}

	tests := []struct {
		name   string
		setup  func(server *testJWKSServer)
		signer testSigner
	}{
		{
			name: "clave RSA menor a 2048 bits",
			setup: func(server *testJWKSServer) {
				server.setKeys(weak)
			},
			signer: weak,
		},
		{
			name: "kid duplicado",
			setup: func(server *testJWKSServer) {
				server.setKeys(strong, strong)
			},
			signer: strong,
		},
		{
			name: "JWKS vacío",
			setup: func(server *testJWKSServer) {
				server.setResponse(http.StatusOK, `{"keys":[]}`)
			},
			signer: strong,
		},
		{
			name: "JWKS mal formado",
			setup: func(server *testJWKSServer) {
				server.setResponse(http.StatusOK, `{"keys":`)
			},
			signer: strong,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := newTestJWKSServer(t, strong)
			tc.setup(server)
			validator := newTestValidator(t, server, 0)

			raw := signTestToken(t, tc.signer, validAccessClaims(time.Now()))
			if _, err := validator.Validate(context.Background(), raw); err == nil {
				t.Fatal("Validate() aceptó un token con un JWKS inválido")
			}
		})
	}
}

func TestNewValidatorRejectsIncompleteConfig(t *testing.T) {
	base := Config{
		Issuer:   testIssuer,
		JWKSURL:  "http://localhost:8100/auth/v1/oidc/certs",
		Audience: testAudience,
	}

	tests := []struct {
		name   string
		mutate func(*Config)
	}{
		{name: "sin issuer", mutate: func(c *Config) { c.Issuer = "" }},
		{name: "sin JWKS", mutate: func(c *Config) { c.JWKSURL = "" }},
		{name: "sin audiencia", mutate: func(c *Config) { c.Audience = "" }},
		{name: "URL sin esquema", mutate: func(c *Config) { c.JWKSURL = "localhost:8100/certs" }},
		{name: "URL con esquema no HTTP", mutate: func(c *Config) { c.JWKSURL = "ftp://localhost/certs" }},
	}

	if _, err := NewValidator(base); err != nil {
		t.Fatalf("la configuración base debía ser válida: %v", err)
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := base
			tc.mutate(&cfg)
			if _, err := NewValidator(cfg); err == nil {
				t.Fatal("NewValidator() aceptó una configuración incompleta")
			}
		})
	}
}

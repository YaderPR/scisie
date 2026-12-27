// Package auth valida tokens OIDC/JWT contra el JWKS de Rauthy.
package auth

import (
	"context"
	"crypto/ed25519"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	defaultCacheTTL    = 5 * time.Minute
	defaultHTTPTimeout = 5 * time.Second
	defaultLeeway      = 30 * time.Second
	maxJWKSBodyBytes   = 1 << 20
	minRSABits         = 2048
)

var allowedAlgorithms = []string{"RS256", "RS384", "RS512", "EdDSA"}

// Config agrupa los datos necesarios para validar los JWT emitidos por Rauthy.
type Config struct {
	Issuer     string
	JWKSURL    string
	Audience   string
	HTTPClient *http.Client
	CacheTTL   time.Duration
}

// Claims representa los claims del token de acceso de Rauthy que SCISIE usa.
// El resto de claims (exp, iat, nbf, iss, aud, sub) se validan mediante
// jwt.RegisteredClaims.
type Claims struct {
	Typ      string `json:"typ"`
	Email    string `json:"email,omitempty"`
	ClientID string `json:"client_id,omitempty"`
	jwt.RegisteredClaims
}

// Validator verifica la firma, emisor, audiencia y vigencia de los JWT de
// Rauthy, usando las claves públicas publicadas en su JWKS con una caché corta.
type Validator struct {
	issuer   string
	audience string
	jwksURL  string
	client   *http.Client
	cacheTTL time.Duration

	mu        sync.RWMutex
	keys      map[string]signingKey
	fetchedAt time.Time
	refreshMu sync.Mutex
}

type signingKey struct {
	key any
	alg string
}

type jwksDocument struct {
	Keys []jwk `json:"keys"`
}

type jwk struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	N   string `json:"n"`
	E   string `json:"e"`
	Crv string `json:"crv"`
	X   string `json:"x"`
}

// NewValidator construye un validador JWT con la configuración indicada.
// Falla si falta algún dato obligatorio o la URL del JWKS no es válida.
func NewValidator(cfg Config) (*Validator, error) {
	issuer := strings.TrimSpace(cfg.Issuer)
	jwksURL := strings.TrimSpace(cfg.JWKSURL)
	audience := strings.TrimSpace(cfg.Audience)

	if issuer == "" || jwksURL == "" || audience == "" {
		return nil, errors.New("configuración OIDC incompleta: issuer, JWKS URL y audiencia son obligatorios")
	}

	parsedURL, err := url.Parse(jwksURL)
	if err != nil || parsedURL.Host == "" || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		return nil, fmt.Errorf("URL de JWKS inválida: %q", jwksURL)
	}

	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: defaultHTTPTimeout}
	}

	cacheTTL := cfg.CacheTTL
	if cacheTTL <= 0 {
		cacheTTL = defaultCacheTTL
	}

	return &Validator{
		issuer:   issuer,
		audience: audience,
		jwksURL:  jwksURL,
		client:   client,
		cacheTTL: cacheTTL,
		keys:     make(map[string]signingKey),
	}, nil
}

// Validate comprueba el token de acceso y devuelve sus claims. Cualquier
// fallo (firma, emisor, audiencia, expiración, tipo o sub ausente) se rechaza.
func (v *Validator) Validate(ctx context.Context, rawToken string) (*Claims, error) {
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return nil, errors.New("token vacío")
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(rawToken, claims, v.keyFunc(ctx),
		jwt.WithValidMethods(allowedAlgorithms),
		jwt.WithIssuer(v.issuer),
		jwt.WithAudience(v.audience),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithLeeway(defaultLeeway),
	)
	if err != nil {
		return nil, fmt.Errorf("JWT inválido: %w", err)
	}
	if token == nil || !token.Valid {
		return nil, errors.New("JWT inválido")
	}
	if strings.TrimSpace(claims.Subject) == "" {
		return nil, errors.New("JWT sin sub")
	}
	if claims.Typ != "Bearer" {
		return nil, errors.New("JWT no es un token de acceso")
	}

	return claims, nil
}

func (v *Validator) keyFunc(ctx context.Context) jwt.Keyfunc {
	return func(token *jwt.Token) (any, error) {
		alg := token.Method.Alg()
		if !isAllowedAlgorithm(alg) {
			return nil, fmt.Errorf("algoritmo de firma no permitido: %s", alg)
		}

		kid, ok := token.Header["kid"].(string)
		if !ok || strings.TrimSpace(kid) == "" {
			return nil, errors.New("JWT sin kid")
		}

		return v.signingKey(ctx, kid, alg)
	}
}

func isAllowedAlgorithm(alg string) bool {
	for _, allowed := range allowedAlgorithms {
		if alg == allowed {
			return true
		}
	}
	return false
}

func (v *Validator) signingKey(ctx context.Context, kid, alg string) (any, error) {
	v.mu.RLock()
	entry, found := v.keys[kid]
	fetchedAt := v.fetchedAt
	v.mu.RUnlock()

	if found && !fetchedAt.IsZero() && time.Since(fetchedAt) < v.cacheTTL {
		return keyForAlgorithm(entry, kid, alg)
	}

	if err := v.refreshKeys(ctx, fetchedAt); err != nil {
		return nil, err
	}

	v.mu.RLock()
	entry, found = v.keys[kid]
	v.mu.RUnlock()
	if !found {
		return nil, fmt.Errorf("clave %q no encontrada en JWKS", kid)
	}

	return keyForAlgorithm(entry, kid, alg)
}

func keyForAlgorithm(entry signingKey, kid, alg string) (any, error) {
	if entry.alg != "" && entry.alg != alg {
		return nil, fmt.Errorf("el algoritmo %q no coincide con la clave %q", alg, kid)
	}
	return entry.key, nil
}

// refreshKeys descarga el JWKS y reemplaza la caché. Si otra goroutine ya
// actualizó la caché después de previous, no repite la descarga.
func (v *Validator) refreshKeys(ctx context.Context, previous time.Time) error {
	v.refreshMu.Lock()
	defer v.refreshMu.Unlock()

	v.mu.RLock()
	current := v.fetchedAt
	v.mu.RUnlock()
	if current.After(previous) {
		return nil
	}

	keys, err := v.fetchKeys(ctx)
	if err != nil {
		return err
	}

	v.mu.Lock()
	v.keys = keys
	v.fetchedAt = time.Now()
	v.mu.Unlock()
	return nil
}

func (v *Validator) fetchKeys(ctx context.Context) (map[string]signingKey, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.jwksURL, nil)
	if err != nil {
		return nil, fmt.Errorf("solicitud JWKS inválida: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := v.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("no se pudo obtener el JWKS: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("el JWKS respondió con estado %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxJWKSBodyBytes+1))
	if err != nil {
		return nil, fmt.Errorf("no se pudo leer el JWKS: %w", err)
	}
	if len(data) > maxJWKSBodyBytes {
		return nil, errors.New("la respuesta del JWKS es demasiado grande")
	}

	var doc jwksDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("JWKS inválido: %w", err)
	}
	if len(doc.Keys) == 0 {
		return nil, errors.New("el JWKS no contiene claves")
	}

	keys := make(map[string]signingKey, len(doc.Keys))
	for _, item := range doc.Keys {
		parsed, supported, err := parseJWK(item)
		if err != nil {
			return nil, fmt.Errorf("clave JWKS inválida: %w", err)
		}
		if !supported {
			continue
		}
		if _, duplicate := keys[parsed.kid]; duplicate {
			return nil, fmt.Errorf("el JWKS contiene el kid duplicado %q", parsed.kid)
		}
		keys[parsed.kid] = parsed.signingKey
	}
	if len(keys) == 0 {
		return nil, errors.New("el JWKS no contiene claves compatibles")
	}

	return keys, nil
}

type parsedSigningKey struct {
	signingKey
	kid string
}

func parseJWK(item jwk) (parsedSigningKey, bool, error) {
	if item.Use != "" && item.Use != "sig" {
		return parsedSigningKey{}, false, nil
	}
	if strings.TrimSpace(item.Kid) == "" {
		return parsedSigningKey{}, false, errors.New("clave sin kid")
	}

	switch item.Kty {
	case "RSA":
		nBytes, err := base64.RawURLEncoding.DecodeString(item.N)
		if err != nil || len(nBytes) == 0 {
			return parsedSigningKey{}, false, fmt.Errorf("módulo RSA inválido en kid %q", item.Kid)
		}
		eBytes, err := base64.RawURLEncoding.DecodeString(item.E)
		if err != nil || len(eBytes) == 0 || len(eBytes) > 8 {
			return parsedSigningKey{}, false, fmt.Errorf("exponente RSA inválido en kid %q", item.Kid)
		}

		var exponent uint64
		for _, b := range eBytes {
			exponent = exponent<<8 | uint64(b)
		}
		if exponent < 3 || exponent > math.MaxInt32 || exponent%2 == 0 {
			return parsedSigningKey{}, false, fmt.Errorf("exponente RSA inválido en kid %q", item.Kid)
		}

		modulus := new(big.Int).SetBytes(nBytes)
		if modulus.BitLen() < minRSABits {
			return parsedSigningKey{}, false, fmt.Errorf("clave RSA de %d bits en kid %q; mínimo %d", modulus.BitLen(), item.Kid, minRSABits)
		}

		return parsedSigningKey{
			signingKey: signingKey{key: &rsa.PublicKey{N: modulus, E: int(exponent)}, alg: item.Alg},
			kid:        item.Kid,
		}, true, nil

	case "OKP":
		if item.Crv != "Ed25519" {
			return parsedSigningKey{}, false, nil
		}
		if item.Alg != "" && item.Alg != "EdDSA" {
			return parsedSigningKey{}, false, nil
		}
		xBytes, err := base64.RawURLEncoding.DecodeString(item.X)
		if err != nil || len(xBytes) != ed25519.PublicKeySize {
			return parsedSigningKey{}, false, fmt.Errorf("clave Ed25519 inválida en kid %q", item.Kid)
		}

		return parsedSigningKey{
			signingKey: signingKey{key: ed25519.PublicKey(xBytes), alg: item.Alg},
			kid:        item.Kid,
		}, true, nil

	default:
		return parsedSigningKey{}, false, nil
	}
}

// Package authz implementa el cliente interno que consulta a authz-service
// para resolver el estado y los permisos del usuario autenticado. Los demás
// servicios lo usan para autorizar peticiones sin leer el esquema authz ni
// conocer la API key de Rauthy (RNF-19, RNF-20).
package authz

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultHTTPTimeout = 5 * time.Second
	maxResponseBytes   = 1 << 20
)

// Errores de autorización que los handlers traducen a códigos HTTP.
var (
	ErrUnauthorized = errors.New("token inválido o expirado")
	ErrInactive     = errors.New("usuario inactivo")
	ErrUnavailable  = errors.New("no se pudo verificar la autorización")
)

// RoleRef es la referencia resumida de un rol devuelta por authz-service.
type RoleRef struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Activo bool   `json:"activo"`
}

// Identity es la identidad verificada por authz-service: estado del espejo
// local, roles y permisos efectivos.
type Identity struct {
	Sub      string    `json:"sub"`
	Email    string    `json:"email"`
	Nombre   string    `json:"nombre"`
	Estado   string    `json:"estado"`
	Roles    []RoleRef `json:"roles"`
	Permisos []string  `json:"permisos"`
}

// HasPermission indica si la identidad posee el permiso solicitado.
func (i *Identity) HasPermission(permission string) bool {
	if i == nil {
		return false
	}
	for _, item := range i.Permisos {
		if item == permission {
			return true
		}
	}
	return false
}

// Config agrupa la configuración del cliente interno de authz-service.
type Config struct {
	BaseURL    string
	HTTPClient *http.Client
}

// Client consulta GET /auth/me con el token del usuario. No cachea
// identidades: cada petición verifica estado y permisos actuales para que una
// desactivación o un cambio de rol apliquen de inmediato (RNF-20).
type Client struct {
	baseURL string
	http    *http.Client
}

// NewClient valida la URL base y construye el cliente.
func NewClient(cfg Config) (*Client, error) {
	raw := strings.TrimSpace(cfg.BaseURL)
	if raw == "" {
		return nil, errors.New("falta la URL de authz-service")
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("URL de authz-service inválida: %q", raw)
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: defaultHTTPTimeout}
	}
	return &Client{baseURL: strings.TrimRight(raw, "/"), http: client}, nil
}

// Check envía el token a authz-service y devuelve la identidad si está activa.
func (c *Client) Check(ctx context.Context, rawToken string) (*Identity, error) {
	if c == nil || c.http == nil || c.baseURL == "" {
		return nil, ErrUnavailable
	}
	token := strings.TrimSpace(rawToken)
	if token == "" {
		return nil, ErrUnauthorized
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/auth/me", nil)
	if err != nil {
		return nil, ErrUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, ErrUnavailable
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		var body Identity
		decoder := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes))
		if err := decoder.Decode(&body); err != nil {
			return nil, ErrUnavailable
		}
		if strings.TrimSpace(body.Sub) == "" {
			return nil, ErrUnavailable
		}
		if body.Estado != "activo" {
			return nil, ErrInactive
		}
		return &body, nil
	case http.StatusUnauthorized:
		return nil, ErrUnauthorized
	case http.StatusForbidden:
		return nil, ErrInactive
	default:
		return nil, fmt.Errorf("%w (HTTP %d)", ErrUnavailable, resp.StatusCode)
	}
}

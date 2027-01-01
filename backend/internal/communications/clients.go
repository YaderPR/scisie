package communications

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

	"scisie/backend/internal/platform/internaltoken"
)

const (
	clientTimeout      = 5 * time.Second
	maxClientBodyBytes = 2 << 20
)

// HTTPAuthzClient consulta el directorio interno de authz-service con el
// token servicio a servicio (X-Internal-Token). No usa JWT de usuario porque
// también lo invoca el consumidor de alertas sin sesión.
type HTTPAuthzClient struct {
	baseURL string
	token   string
	http    *http.Client
}

// NewHTTPAuthzClient valida la URL base de authz-service.
func NewHTTPAuthzClient(baseURL, token string, httpClient *http.Client) (*HTTPAuthzClient, error) {
	raw := strings.TrimSpace(baseURL)
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("URL de authz-service inválida: %q", raw)
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: clientTimeout}
	}
	return &HTTPAuthzClient{
		baseURL: strings.TrimRight(raw, "/"),
		token:   strings.TrimSpace(token),
		http:    httpClient,
	}, nil
}

func (c *HTTPAuthzClient) do(ctx context.Context, path string, out any) error {
	if c == nil || c.http == nil {
		return ErrUpstream
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set(internaltoken.Header, c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		if err := json.NewDecoder(io.LimitReader(resp.Body, maxClientBodyBytes)).Decode(out); err != nil {
			return fmt.Errorf("%w: respuesta inválida de authz-service", ErrUpstream)
		}
		return nil
	case http.StatusNotFound:
		return ErrNotFound
	default:
		return fmt.Errorf("%w: authz-service respondió HTTP %d", ErrUpstream, resp.StatusCode)
	}
}

func (c *HTTPAuthzClient) ListActiveUsers(ctx context.Context) ([]DirectorioUsuario, error) {
	return c.listUsers(ctx, "")
}

func (c *HTTPAuthzClient) ListActiveUsersByRole(ctx context.Context, role string) ([]DirectorioUsuario, error) {
	return c.listUsers(ctx, strings.TrimSpace(role))
}

func (c *HTTPAuthzClient) listUsers(ctx context.Context, role string) ([]DirectorioUsuario, error) {
	query := url.Values{}
	query.Set("estado", "activo")
	if role != "" {
		query.Set("rol", role)
	}
	var body struct {
		Usuarios []DirectorioUsuario `json:"usuarios"`
	}
	if err := c.do(ctx, "/internal/usuarios?"+query.Encode(), &body); err != nil {
		return nil, err
	}
	out := make([]DirectorioUsuario, 0, len(body.Usuarios))
	for _, user := range body.Usuarios {
		if strings.ToLower(user.Estado) != "activo" {
			continue
		}
		out = append(out, user)
	}
	return out, nil
}

func (c *HTTPAuthzClient) GetUser(ctx context.Context, sub string) (*DirectorioUsuario, error) {
	if strings.TrimSpace(sub) == "" {
		return nil, ErrNotFound
	}
	var body struct {
		Usuario DirectorioUsuario `json:"usuario"`
	}
	if err := c.do(ctx, "/internal/usuarios/"+url.PathEscape(sub), &body); err != nil {
		return nil, err
	}
	user := body.Usuario
	if strings.TrimSpace(user.Sub) == "" {
		return nil, ErrNotFound
	}
	return &user, nil
}

// DirectorioRol es la vista mínima de un rol activo para selectores.
type DirectorioRol struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
}

// ListRoles devuelve los roles activos del directorio de authz-service.
func (c *HTTPAuthzClient) ListRoles(ctx context.Context) ([]DirectorioRol, error) {
	var body struct {
		Roles []DirectorioRol `json:"roles"`
	}
	if err := c.do(ctx, "/internal/roles", &body); err != nil {
		return nil, err
	}
	if body.Roles == nil {
		body.Roles = []DirectorioRol{}
	}
	return body.Roles, nil
}

// HTTPCoreClient consulta core-api para validar el vínculo opcional de un
// hilo con un equipo del inventario.
type HTTPCoreClient struct {
	baseURL string
	token   string
	http    *http.Client
}

// NewHTTPCoreClient valida la URL base de core-api.
func NewHTTPCoreClient(baseURL, token string, httpClient *http.Client) (*HTTPCoreClient, error) {
	raw := strings.TrimSpace(baseURL)
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("URL de core-api inválida: %q", raw)
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: clientTimeout}
	}
	return &HTTPCoreClient{
		baseURL: strings.TrimRight(raw, "/"),
		token:   strings.TrimSpace(token),
		http:    httpClient,
	}, nil
}

func (c *HTTPCoreClient) GetEquipo(ctx context.Context, id string) (*EquipoResumen, error) {
	if c == nil || c.http == nil {
		return nil, ErrUpstream
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/internal/equipos/"+url.PathEscape(id), nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set(internaltoken.Header, c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		var equipo EquipoResumen
		if err := json.NewDecoder(io.LimitReader(resp.Body, maxClientBodyBytes)).Decode(&equipo); err != nil {
			return nil, fmt.Errorf("%w: respuesta inválida de core-api", ErrUpstream)
		}
		if equipo.ID == "" {
			return nil, errors.New("core-api devolvió un equipo vacío")
		}
		return &equipo, nil
	case http.StatusNotFound:
		return nil, ErrNotFound
	default:
		return nil, fmt.Errorf("%w: core-api respondió HTTP %d", ErrUpstream, resp.StatusCode)
	}
}

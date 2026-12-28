// Package rauthy encapsula el cliente HTTP de la Admin API de Rauthy que usa
// authz-service para crear, actualizar y compensar identidades.
package rauthy

import (
	"bytes"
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
	defaultTimeout = 5 * time.Second
	maxBodyBytes   = 1 << 20
)

// APIError representa una respuesta no exitosa de la Admin API. El mensaje de
// Rauthy se conserva solo para diagnóstico interno; nunca se devuelve al
// cliente ni se registra con datos sensibles.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	if e.StatusCode == 0 {
		return "error de comunicación con la Admin API de Rauthy"
	}
	return fmt.Sprintf("la Admin API de Rauthy respondió HTTP %d", e.StatusCode)
}

// IsUpstreamAuth indica si Rauthy rechazó la API key o el permiso configurado.
func (e *APIError) IsUpstreamAuth() bool {
	return e.StatusCode == http.StatusUnauthorized || e.StatusCode == http.StatusForbidden
}

// Client es un cliente de la Admin API de Rauthy autenticado con API-Key.
type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

// NewClient valida la URL base y la API key, y construye el cliente.
func NewClient(baseURL, apiKey string, httpClient *http.Client) (*Client, error) {
	baseURL = strings.TrimSpace(baseURL)
	apiKey = strings.TrimSpace(apiKey)

	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("URL base de Rauthy inválida")
	}
	if apiKey == "" {
		return nil, errors.New("falta RAUTHY_API_KEY para la Admin API de Rauthy")
	}

	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultTimeout}
	}

	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		http:    httpClient,
	}, nil
}

// User es el subconjunto de la respuesta de usuario de Rauthy que usa SCISIE.
type User struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	Enabled       bool   `json:"enabled"`
	EmailVerified bool   `json:"email_verified"`
}

// NewUserInput es el alta mínima de una identidad en Rauthy. La contraseña no
// se envía: Rauthy crea un enlace de primer acceso y lo envía por correo.
type NewUserInput struct {
	Email string
}

type newUserRequest struct {
	Email    string   `json:"email"`
	Language string   `json:"language"`
	Roles    []string `json:"roles"`
}

// PatchValue es una entrada de la operación PATCH de Rauthy: clave plana del
// usuario y nuevo valor JSON.
type PatchValue struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

type patchOperation struct {
	Put []PatchValue `json:"put"`
	Del []string     `json:"del"`
}

// CreateUser crea una identidad en Rauthy mediante POST /users. Rauthy
// devuelve el usuario con su UUID, que se usa como sub del espejo local.
func (c *Client) CreateUser(ctx context.Context, input NewUserInput) (*User, error) {
	body := newUserRequest{
		Email:    strings.TrimSpace(input.Email),
		Language: "es",
		Roles:    []string{},
	}

	var user User
	if err := c.doJSON(ctx, http.MethodPost, "/users", body, &user); err != nil {
		return nil, err
	}
	if strings.TrimSpace(user.ID) == "" {
		return nil, &APIError{StatusCode: http.StatusBadGateway, Message: "respuesta de Rauthy sin id"}
	}
	return &user, nil
}

// PatchUser modifica solo los campos indicados mediante PATCH /users/{id}.
// Al ser una operación parcial, Rauthy conserva roles, grupos, contraseña y
// valores de perfil que SCISIE no gestiona.
func (c *Client) PatchUser(ctx context.Context, id string, put []PatchValue, del []string) (*User, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("id de usuario vacío")
	}
	if put == nil {
		put = []PatchValue{}
	}
	if del == nil {
		del = []string{}
	}

	var user User
	if err := c.doJSON(ctx, http.MethodPatch, "/users/"+url.PathEscape(id), patchOperation{Put: put, Del: del}, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

// DeleteUser elimina una identidad en Rauthy. Se usa para compensar el alta
// cuando falla el registro del espejo local.
func (c *Client) DeleteUser(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return errors.New("id de usuario vacío")
	}
	return c.doJSON(ctx, http.MethodDelete, "/users/"+url.PathEscape(id), nil, nil)
}

func (c *Client) doJSON(ctx context.Context, method, path string, payload, out any) error {
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("no se pudo serializar la petición a Rauthy: %w", err)
		}
		body = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("no se pudo construir la petición a Rauthy: %w", err)
	}
	req.Header.Set("Authorization", "API-Key "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return &APIError{StatusCode: 0, Message: "error de red"}
	}
	defer resp.Body.Close()

	limited := io.LimitReader(resp.Body, maxBodyBytes)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &APIError{StatusCode: resp.StatusCode}
		var errorBody struct {
			Message string `json:"message"`
		}
		if err := json.NewDecoder(limited).Decode(&errorBody); err == nil {
			apiErr.Message = strings.TrimSpace(errorBody.Message)
		}
		return apiErr
	}

	if out == nil {
		_, _ = io.Copy(io.Discard, limited)
		return nil
	}
	if err := json.NewDecoder(limited).Decode(out); err != nil {
		return &APIError{StatusCode: http.StatusBadGateway, Message: "respuesta JSON inválida"}
	}
	return nil
}

package authz

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewClientValidaURL(t *testing.T) {
	for _, raw := range []string{"", "   ", "authz-service", "ftp://authz.local", "http://"} {
		if _, err := NewClient(Config{BaseURL: raw}); err == nil {
			t.Fatalf("NewClient(%q) debía fallar", raw)
		}
	}

	client, err := NewClient(Config{BaseURL: "http://authz.local:8101/"})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if client.baseURL != "http://authz.local:8101" {
		t.Fatalf("baseURL = %q", client.baseURL)
	}
}

func TestCheckDevuelveIdentidadActiva(t *testing.T) {
	const token = "token-de-prueba-secreto"
	var gotAuth, gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		_ = json.NewEncoder(w).Encode(map[string]any{
			"sub":      "6zvIxhQH5tk3b4QQVPBsTAnC",
			"email":    "operador@scisie.local",
			"nombre":   "Operador",
			"estado":   "activo",
			"roles":    []map[string]any{{"id": "r1", "nombre": "operador", "activo": true}},
			"permisos": []string{"catalogos.gestionar", "equipos.ver"},
		})
	}))
	defer server.Close()

	client, err := NewClient(Config{BaseURL: server.URL, HTTPClient: server.Client()})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	identity, err := client.Check(context.Background(), token)
	if err != nil {
		t.Fatalf("Check devolvió error: %v", err)
	}
	if gotPath != "/auth/me" {
		t.Fatalf("ruta = %q; se esperaba /auth/me", gotPath)
	}
	if gotAuth != "Bearer "+token {
		t.Fatalf("header Authorization inesperado: %q", gotAuth)
	}
	if identity.Sub != "6zvIxhQH5tk3b4QQVPBsTAnC" || identity.Estado != "activo" || len(identity.Roles) != 1 {
		t.Fatalf("identidad inesperada: %+v", identity)
	}
	if !identity.HasPermission("catalogos.gestionar") || identity.HasPermission("usuarios.gestionar") {
		t.Fatalf("permisos inesperados: %+v", identity.Permisos)
	}
}

func TestCheckTraduceErrores(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		wantErr error
	}{
		{name: "401", status: http.StatusUnauthorized, body: `{"error":"token inválido o expirado"}`, wantErr: ErrUnauthorized},
		{name: "403 inactivo", status: http.StatusForbidden, body: `{"error":"usuario inactivo"}`, wantErr: ErrInactive},
		{name: "200 inactivo defensivo", status: http.StatusOK, body: `{"sub":"abc","estado":"inactivo"}`, wantErr: ErrInactive},
		{name: "503", status: http.StatusServiceUnavailable, body: `{"error":"no disponible"}`, wantErr: ErrUnavailable},
		{name: "500", status: http.StatusInternalServerError, body: `{"error":"fallo"}`, wantErr: ErrUnavailable},
		{name: "json inválido", status: http.StatusOK, body: `no es json`, wantErr: ErrUnavailable},
		{name: "sin sub", status: http.StatusOK, body: `{"estado":"activo"}`, wantErr: ErrUnavailable},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()

			client, err := NewClient(Config{BaseURL: server.URL, HTTPClient: server.Client()})
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			_, err = client.Check(context.Background(), "token")
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v; se esperaba %v", err, tc.wantErr)
			}
		})
	}
}

func TestCheckFallaCerradoSinRedOToken(t *testing.T) {
	client, err := NewClient(Config{BaseURL: "http://127.0.0.1:1"})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if _, err := client.Check(context.Background(), "token"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("error sin red = %v; se esperaba ErrUnavailable", err)
	}
	if _, err := client.Check(context.Background(), "  "); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("error sin token = %v; se esperaba ErrUnauthorized", err)
	}
	var empty *Client
	if _, err := empty.Check(context.Background(), "token"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("error con cliente nil = %v; se esperaba ErrUnavailable", err)
	}
}

func TestCheckNoExponeElTokenEnErrores(t *testing.T) {
	const token = "token-ultra-secreto-123"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client, err := NewClient(Config{BaseURL: server.URL, HTTPClient: server.Client()})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	_, err = client.Check(context.Background(), token)
	if err == nil {
		t.Fatal("se esperaba error")
	}
	if strings.Contains(err.Error(), token) {
		t.Fatalf("el error no debe contener el token: %v", err)
	}
}

package rauthy

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const (
	testAPIKey    = "scisie-test$secreto-de-prueba"
	testUserID    = "11111111-1111-4111-8111-111111111111"
	testUserEmail = "persona@scisie.local"
)

func TestNewClientValidaConfiguracion(t *testing.T) {
	if _, err := NewClient("http://localhost:8100/auth/v1", "", nil); err == nil {
		t.Fatal("se esperaba error sin API key")
	}
	if _, err := NewClient("ftp://localhost", testAPIKey, nil); err == nil {
		t.Fatal("se esperaba error con URL inválida")
	}
	client, err := NewClient("http://localhost:8100/auth/v1/", testAPIKey, nil)
	if err != nil {
		t.Fatalf("cliente válido rechazado: %v", err)
	}
	if client.baseURL != "http://localhost:8100/auth/v1" {
		t.Fatalf("baseURL = %q", client.baseURL)
	}
}

func TestCreateUserEnviaAPIKeyYPayloadMinimo(t *testing.T) {
	var gotMethod, gotPath, gotAuth string
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &gotBody); err != nil {
			t.Errorf("body no es JSON: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"` + testUserID + `","email":"` + testUserEmail + `","enabled":true,"email_verified":false}`))
	}))
	defer server.Close()

	client, err := NewClient(server.URL+"/auth/v1", testAPIKey, server.Client())
	if err != nil {
		t.Fatalf("no se pudo crear el cliente: %v", err)
	}
	user, err := client.CreateUser(context.Background(), NewUserInput{Email: testUserEmail})
	if err != nil {
		t.Fatalf("CreateUser devolvió error: %v", err)
	}
	if user.ID != testUserID || !user.Enabled {
		t.Fatalf("usuario inesperado: %+v", user)
	}
	if gotMethod != http.MethodPost || gotPath != "/auth/v1/users" {
		t.Fatalf("petición = %s %s", gotMethod, gotPath)
	}
	if gotAuth != "API-Key "+testAPIKey {
		t.Fatalf("header Authorization inesperado: %q", gotAuth)
	}
	if gotBody["email"] != testUserEmail || gotBody["language"] != "es" {
		t.Fatalf("payload inesperado: %#v", gotBody)
	}
	roles, ok := gotBody["roles"].([]any)
	if !ok || len(roles) != 0 {
		t.Fatalf("roles debe ser un array vacío: %#v", gotBody["roles"])
	}
	if _, exists := gotBody["given_name"]; exists {
		t.Fatalf("no debe enviarse given_name vacío: %#v", gotBody)
	}
}

func TestPatchUserSoloEnviaCamposIndicados(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody PatchOpPayload
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("body no es JSON: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"` + testUserID + `","email":"` + testUserEmail + `","enabled":false}`))
	}))
	defer server.Close()

	client, err := NewClient(server.URL+"/auth/v1", testAPIKey, server.Client())
	if err != nil {
		t.Fatalf("no se pudo crear el cliente: %v", err)
	}
	user, err := client.PatchUser(context.Background(), testUserID, []PatchValue{{Key: "enabled", Value: false}}, nil)
	if err != nil {
		t.Fatalf("PatchUser devolvió error: %v", err)
	}
	if user.Enabled {
		t.Fatalf("se esperaba enabled=false: %+v", user)
	}
	if gotMethod != http.MethodPatch || gotPath != "/auth/v1/users/"+testUserID {
		t.Fatalf("petición = %s %s", gotMethod, gotPath)
	}
	if len(gotBody.Put) != 1 || gotBody.Put[0].Key != "enabled" || len(gotBody.Del) != 0 {
		t.Fatalf("patch inesperado: %#v", gotBody)
	}
}

// PatchOpPayload replica el JSON de PatchOp para inspeccionarlo en pruebas.
type PatchOpPayload struct {
	Put []struct {
		Key   string `json:"key"`
		Value any    `json:"value"`
	} `json:"put"`
	Del []string `json:"del"`
}

func TestDeleteUserYPropagacionDeErroresSinFiltrarLaClave(t *testing.T) {
	var gotMethod, gotPath string
	status := http.StatusNoContent
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if status != http.StatusNoContent {
			_, _ = w.Write([]byte(`{"error":"Forbidden","message":"API key lacks permission"}`))
		}
	}))
	defer server.Close()

	client, err := NewClient(server.URL+"/auth/v1", testAPIKey, server.Client())
	if err != nil {
		t.Fatalf("no se pudo crear el cliente: %v", err)
	}
	if err := client.DeleteUser(context.Background(), testUserID); err != nil {
		t.Fatalf("DeleteUser devolvió error: %v", err)
	}
	if gotMethod != http.MethodDelete || gotPath != "/auth/v1/users/"+testUserID {
		t.Fatalf("petición = %s %s", gotMethod, gotPath)
	}

	status = http.StatusForbidden
	_, err = client.CreateUser(context.Background(), NewUserInput{Email: testUserEmail})
	if err == nil {
		t.Fatal("se esperaba error con HTTP 403")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("tipo de error = %T; se esperaba *APIError", err)
	}
	if !apiErr.IsUpstreamAuth() || apiErr.StatusCode != http.StatusForbidden {
		t.Fatalf("error inesperado: %+v", apiErr)
	}
	if strings.Contains(err.Error(), testAPIKey) || strings.Contains(apiErr.Message, testAPIKey) {
		t.Fatal("el error no debe contener la API key")
	}
}

func TestPatchUserYDeleteUserRechazanIDVacio(t *testing.T) {
	client, err := NewClient("http://localhost:8100/auth/v1", testAPIKey, nil)
	if err != nil {
		t.Fatalf("no se pudo crear el cliente: %v", err)
	}
	if _, err := client.PatchUser(context.Background(), "  ", nil, nil); err == nil {
		t.Fatal("PatchUser debe rechazar id vacío")
	}
	if err := client.DeleteUser(context.Background(), "  "); err == nil {
		t.Fatal("DeleteUser debe rechazar id vacío")
	}
}

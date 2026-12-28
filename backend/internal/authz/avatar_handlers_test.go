package authz

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func multipartAvatarRequest(t *testing.T, method, path, field string, data []byte) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile(field, "avatar.png")
	if err != nil {
		t.Fatalf("no se pudo crear el campo multipart: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("no se pudo escribir el archivo multipart: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("no se pudo cerrar el multipart: %v", err)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func TestAuthMeIncluyeMetadatosDeAvatar(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator, signer := newAuthzTestValidator(t)
	identity := adminIdentity()
	identity.Avatar = &Avatar{
		Mime:          "image/png",
		TamanoBytes:   123,
		Sha256:        strings.Repeat("a", 64),
		ActualizadoEn: time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC),
	}
	service := &fakeAuthzService{identity: identity}
	router := gin.New()
	RegisterRoutes(router, validator, service, testLogger())

	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+signer.token(t, authzTestClaims(time.Now())))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("estado = %d; se esperaba 200 (cuerpo: %s)", rec.Code, rec.Body.String())
	}
	var body struct {
		Avatar *Avatar `json:"avatar"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("respuesta JSON inválida: %v", err)
	}
	if body.Avatar == nil || body.Avatar.Mime != "image/png" || body.Avatar.TamanoBytes != 123 {
		t.Fatalf("avatar = %+v", body.Avatar)
	}
}

func TestAvatarPropioSubidaYDescarga(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator, signer := newAuthzTestValidator(t)
	pngData := testPNG(t)
	meta := &Avatar{
		Mime:          "image/png",
		TamanoBytes:   len(pngData),
		Sha256:        strings.Repeat("b", 64),
		ActualizadoEn: time.Now(),
	}
	identity := adminIdentity()
	service := &fakeAuthzService{
		identity:      identity,
		updatedAvatar: meta,
		avatarMeta:    meta,
		avatarData:    pngData,
	}
	router := gin.New()
	RegisterRoutes(router, validator, service, testLogger())

	// Subida del avatar propio.
	putReq := multipartAvatarRequest(t, http.MethodPut, "/auth/me/avatar", "avatar", pngData)
	putReq.Header.Set("Authorization", "Bearer "+signer.token(t, authzTestClaims(time.Now())))
	putRec := httptest.NewRecorder()
	router.ServeHTTP(putRec, putReq)
	if putRec.Code != http.StatusOK {
		t.Fatalf("subida: estado = %d; se esperaba 200 (cuerpo: %s)", putRec.Code, putRec.Body.String())
	}
	var returned Avatar
	if err := json.Unmarshal(putRec.Body.Bytes(), &returned); err != nil {
		t.Fatalf("respuesta JSON inválida: %v", err)
	}
	if returned.Mime != "image/png" || returned.TamanoBytes != len(pngData) {
		t.Fatalf("avatar devuelto = %+v", returned)
	}
	if service.avatarActor != identity.Sub || service.avatarTarget != identity.Sub {
		t.Fatalf("actor/target = %q/%q; se esperaba %q", service.avatarActor, service.avatarTarget, identity.Sub)
	}
	if !bytes.Equal(service.avatarInput, pngData) {
		t.Fatal("el archivo recibido no coincide con el enviado")
	}

	// Descarga del avatar propio con cabeceras seguras.
	getReq := httptest.NewRequest(http.MethodGet, "/auth/me/avatar", nil)
	getReq.Header.Set("Authorization", "Bearer "+signer.token(t, authzTestClaims(time.Now())))
	getRec := httptest.NewRecorder()
	router.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("descarga: estado = %d; se esperaba 200 (cuerpo: %s)", getRec.Code, getRec.Body.String())
	}
	if got := getRec.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := getRec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q", got)
	}
	if !bytes.Equal(getRec.Body.Bytes(), pngData) {
		t.Fatal("el cuerpo descargado no coincide con el PNG")
	}
	if service.avatarGetTarget != identity.Sub {
		t.Fatalf("sub consultado = %q", service.avatarGetTarget)
	}
}

func TestAvatarPropioValidaMultipartYErrores(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator, signer := newAuthzTestValidator(t)

	t.Run("campo faltante", func(t *testing.T) {
		service := &fakeAuthzService{identity: adminIdentity()}
		router := gin.New()
		RegisterRoutes(router, validator, service, testLogger())
		req := multipartAvatarRequest(t, http.MethodPut, "/auth/me/avatar", "otro", testPNG(t))
		req.Header.Set("Authorization", "Bearer "+signer.token(t, authzTestClaims(time.Now())))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("estado = %d; se esperaba 400 (cuerpo: %s)", rec.Code, rec.Body.String())
		}
	})

	t.Run("cuerpo que no es multipart", func(t *testing.T) {
		service := &fakeAuthzService{identity: adminIdentity()}
		router := gin.New()
		RegisterRoutes(router, validator, service, testLogger())
		req := httptest.NewRequest(http.MethodPut, "/auth/me/avatar", strings.NewReader(`{"avatar":"x"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+signer.token(t, authzTestClaims(time.Now())))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("estado = %d; se esperaba 400 (cuerpo: %s)", rec.Code, rec.Body.String())
		}
	})

	tests := []struct {
		name     string
		err      error
		wantCode int
	}{
		{name: "formato inválido", err: &ValidationError{Message: "El avatar debe ser una imagen PNG, JPEG o WebP válida"}, wantCode: http.StatusBadRequest},
		{name: "demasiado grande", err: ErrAvatarTooLarge, wantCode: http.StatusRequestEntityTooLarge},
		{name: "almacenamiento caído", err: ErrStorage, wantCode: http.StatusServiceUnavailable},
		{name: "usuario inexistente", err: ErrNotFound, wantCode: http.StatusNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service := &fakeAuthzService{identity: adminIdentity(), avatarErr: tc.err}
			router := gin.New()
			RegisterRoutes(router, validator, service, testLogger())
			req := multipartAvatarRequest(t, http.MethodPut, "/auth/me/avatar", "avatar", testPNG(t))
			req.Header.Set("Authorization", "Bearer "+signer.token(t, authzTestClaims(time.Now())))
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.wantCode {
				t.Fatalf("estado = %d; se esperaba %d (cuerpo: %s)", rec.Code, tc.wantCode, rec.Body.String())
			}
		})
	}

	t.Run("usuario sin avatar", func(t *testing.T) {
		service := &fakeAuthzService{identity: adminIdentity()}
		router := gin.New()
		RegisterRoutes(router, validator, service, testLogger())
		req := httptest.NewRequest(http.MethodGet, "/auth/me/avatar", nil)
		req.Header.Set("Authorization", "Bearer "+signer.token(t, authzTestClaims(time.Now())))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("estado = %d; se esperaba 404 (cuerpo: %s)", rec.Code, rec.Body.String())
		}
	})
}

func TestAvatarDeOtroUsuarioRequierePermisoDeGestion(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator, signer := newAuthzTestValidator(t)
	pngData := testPNG(t)
	targetSub := "OtroUsuario123456789012"

	t.Run("sin permiso devuelve 403", func(t *testing.T) {
		service := &fakeAuthzService{identity: nonAdminIdentity(), avatarData: pngData}
		router := gin.New()
		RegisterRoutes(router, validator, service, testLogger())

		getReq := httptest.NewRequest(http.MethodGet, "/usuarios/"+targetSub+"/avatar", nil)
		getReq.Header.Set("Authorization", "Bearer "+signer.token(t, authzTestClaims(time.Now())))
		getRec := httptest.NewRecorder()
		router.ServeHTTP(getRec, getReq)
		if getRec.Code != http.StatusForbidden {
			t.Fatalf("GET: estado = %d; se esperaba 403 (cuerpo: %s)", getRec.Code, getRec.Body.String())
		}

		putReq := multipartAvatarRequest(t, http.MethodPut, "/usuarios/"+targetSub+"/avatar", "avatar", pngData)
		putReq.Header.Set("Authorization", "Bearer "+signer.token(t, authzTestClaims(time.Now())))
		putRec := httptest.NewRecorder()
		router.ServeHTTP(putRec, putReq)
		if putRec.Code != http.StatusForbidden {
			t.Fatalf("PUT: estado = %d; se esperaba 403 (cuerpo: %s)", putRec.Code, putRec.Body.String())
		}
		if service.avatarGetTarget != "" || service.avatarTarget != "" {
			t.Fatal("el servicio no debe invocarse sin permiso")
		}
	})

	t.Run("administrador consulta y reemplaza avatar ajeno", func(t *testing.T) {
		identity := adminIdentity()
		service := &fakeAuthzService{
			identity:   identity,
			avatarData: pngData,
			avatarMeta: &Avatar{Mime: "image/png", TamanoBytes: len(pngData), Sha256: strings.Repeat("e", 64)},
		}
		router := gin.New()
		RegisterRoutes(router, validator, service, testLogger())

		getReq := httptest.NewRequest(http.MethodGet, "/usuarios/"+targetSub+"/avatar", nil)
		getReq.Header.Set("Authorization", "Bearer "+signer.token(t, authzTestClaims(time.Now())))
		getRec := httptest.NewRecorder()
		router.ServeHTTP(getRec, getReq)
		if getRec.Code != http.StatusOK || !bytes.Equal(getRec.Body.Bytes(), pngData) {
			t.Fatalf("GET: estado = %d (cuerpo: %s)", getRec.Code, getRec.Body.String())
		}
		if service.avatarGetTarget != targetSub {
			t.Fatalf("sub consultado = %q; se esperaba %q", service.avatarGetTarget, targetSub)
		}

		putReq := multipartAvatarRequest(t, http.MethodPut, "/usuarios/"+targetSub+"/avatar", "avatar", pngData)
		putReq.Header.Set("Authorization", "Bearer "+signer.token(t, authzTestClaims(time.Now())))
		putRec := httptest.NewRecorder()
		router.ServeHTTP(putRec, putReq)
		if putRec.Code != http.StatusOK {
			t.Fatalf("PUT: estado = %d; se esperaba 200 (cuerpo: %s)", putRec.Code, putRec.Body.String())
		}
		if service.avatarTarget != targetSub || service.avatarActor != identity.Sub {
			t.Fatalf("actor/target = %q/%q; se esperaba %q/%q", service.avatarActor, service.avatarTarget, identity.Sub, targetSub)
		}
	})
}

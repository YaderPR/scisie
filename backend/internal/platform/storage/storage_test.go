package storage

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/aws/smithy-go"
)

func TestNewValidaConfiguracion(t *testing.T) {
	valid := Config{
		Endpoint:     "http://localhost:9000",
		Region:       "us-east-1",
		AccessKey:    "clave",
		SecretKey:    "secreto",
		Bucket:       "avatars",
		UsePathStyle: true,
	}

	client, err := New(valid)
	if err != nil {
		t.Fatalf("configuración válida devolvió error: %v", err)
	}
	if client == nil || client.bucket != "avatars" {
		t.Fatalf("cliente inesperado: %+v", client)
	}

	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr string
	}{
		{name: "sin endpoint", mutate: func(c *Config) { c.Endpoint = " " }, wantErr: "endpoint"},
		{name: "sin región", mutate: func(c *Config) { c.Region = "" }, wantErr: "región"},
		{name: "sin access key", mutate: func(c *Config) { c.AccessKey = "" }, wantErr: "credenciales"},
		{name: "sin secret key", mutate: func(c *Config) { c.SecretKey = "" }, wantErr: "credenciales"},
		{name: "sin bucket", mutate: func(c *Config) { c.Bucket = "" }, wantErr: "bucket"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := valid
			tc.mutate(&cfg)
			_, err := New(cfg)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v; se esperaba que mencionara %q", err, tc.wantErr)
			}
		})
	}
}

func TestClienteSinInicializarFallaCerrado(t *testing.T) {
	var nilClient *Client
	if err := nilClient.Put(context.Background(), "clave", []byte("x"), "image/png"); err == nil {
		t.Fatal("Put en cliente nil debe devolver error")
	}
	if _, err := nilClient.Get(context.Background(), "clave"); err == nil {
		t.Fatal("Get en cliente nil debe devolver error")
	}
	if err := nilClient.Delete(context.Background(), "clave"); err == nil {
		t.Fatal("Delete en cliente nil debe devolver error")
	}

	empty := &Client{}
	if err := empty.Put(context.Background(), "clave", []byte("x"), "image/png"); err == nil {
		t.Fatal("Put sin cliente S3 debe devolver error")
	}
	if _, err := empty.Get(context.Background(), "clave"); err == nil {
		t.Fatal("Get sin cliente S3 debe devolver error")
	}
	if err := empty.Delete(context.Background(), "clave"); err == nil {
		t.Fatal("Delete sin cliente S3 debe devolver error")
	}
}

func TestIsNotFound(t *testing.T) {
	for _, code := range []string{"NoSuchKey", "NotFound", "NoSuchBucket"} {
		if !isNotFound(&smithy.GenericAPIError{Code: code, Message: "x"}) {
			t.Errorf("código %q debería considerarse no encontrado", code)
		}
	}
	for _, code := range []string{"AccessDenied", "InternalError", ""} {
		if isNotFound(&smithy.GenericAPIError{Code: code, Message: "x"}) {
			t.Errorf("código %q no debería considerarse no encontrado", code)
		}
	}
	if isNotFound(context.Canceled) || isNotFound(errors.New("otro error")) {
		t.Error("un error que no es de API no debe considerarse no encontrado")
	}
}

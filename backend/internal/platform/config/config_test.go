package config

import "testing"

// clearEnv deja las variables indicadas vacías para que la prueba use los
// valores por defecto aunque el entorno de quien ejecuta `go test` las defina.
func clearEnv(t *testing.T, keys ...string) {
	t.Helper()
	for _, key := range keys {
		t.Setenv(key, "")
	}
}

func TestString(t *testing.T) {
	clearEnv(t, "SCISIE_TEST_STRING")

	if got := String("SCISIE_TEST_STRING", "por-defecto"); got != "por-defecto" {
		t.Fatalf("String sin variable = %q; se esperaba %q", got, "por-defecto")
	}

	t.Setenv("SCISIE_TEST_STRING", "  valor  ")
	if got := String("SCISIE_TEST_STRING", "por-defecto"); got != "valor" {
		t.Fatalf("String con variable = %q; se esperaba %q", got, "valor")
	}

	t.Setenv("SCISIE_TEST_STRING", "   ")
	if got := String("SCISIE_TEST_STRING", "por-defecto"); got != "por-defecto" {
		t.Fatalf("String con espacios = %q; se esperaba %q", got, "por-defecto")
	}
}

func TestAddress(t *testing.T) {
	clearEnv(t, "SCISIE_TEST_ADDR")

	if got := Address("SCISIE_TEST_ADDR", ":8102"); got != ":8102" {
		t.Fatalf("Address por defecto = %q; se esperaba %q", got, ":8102")
	}

	t.Setenv("SCISIE_TEST_ADDR", "0.0.0.0:9102")
	if got := Address("SCISIE_TEST_ADDR", ":8102"); got != "0.0.0.0:9102" {
		t.Fatalf("Address con variable = %q; se esperaba %q", got, "0.0.0.0:9102")
	}
}

func TestBool(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		fallback bool
		want     bool
	}{
		{name: "sin variable usa verdadero", value: "", fallback: true, want: true},
		{name: "sin variable usa falso", value: "", fallback: false, want: false},
		{name: "texto true", value: "true", fallback: false, want: true},
		{name: "texto uno", value: "1", fallback: false, want: true},
		{name: "texto false", value: "false", fallback: true, want: false},
		{name: "texto cero", value: "0", fallback: true, want: false},
		{name: "texto mixto", value: " True ", fallback: false, want: true},
		{name: "valor inválido usa fallback", value: "quizá", fallback: true, want: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			clearEnv(t, "SCISIE_TEST_BOOL")
			if tc.value != "" {
				t.Setenv("SCISIE_TEST_BOOL", tc.value)
			}
			if got := Bool("SCISIE_TEST_BOOL", tc.fallback); got != tc.want {
				t.Fatalf("Bool(%q, %v) = %v; se esperaba %v", tc.value, tc.fallback, got, tc.want)
			}
		})
	}
}

func TestRauthDefaults(t *testing.T) {
	clearEnv(t, "RAUTHY_ISSUER", "RAUTHY_JWKS_URL", "RAUTHY_CLIENT_ID")

	got := Rauth()
	if got.Issuer != "http://localhost:8100/auth/v1/" {
		t.Errorf("Issuer = %q", got.Issuer)
	}
	if got.JWKSURL != "http://localhost:8100/auth/v1/oidc/certs" {
		t.Errorf("JWKSURL = %q", got.JWKSURL)
	}
	if got.ClientID != "scisie-frontend" {
		t.Errorf("ClientID = %q", got.ClientID)
	}
}

func TestRauthOverrides(t *testing.T) {
	t.Setenv("RAUTHY_ISSUER", "https://id.example.test/auth/v1/")
	t.Setenv("RAUTHY_JWKS_URL", "https://id.example.test/auth/v1/oidc/certs")
	t.Setenv("RAUTHY_CLIENT_ID", "otro-cliente")

	got := Rauth()
	if got.Issuer != "https://id.example.test/auth/v1/" {
		t.Errorf("Issuer = %q", got.Issuer)
	}
	if got.JWKSURL != "https://id.example.test/auth/v1/oidc/certs" {
		t.Errorf("JWKSURL = %q", got.JWKSURL)
	}
	if got.ClientID != "otro-cliente" {
		t.Errorf("ClientID = %q", got.ClientID)
	}
}

func TestPostgresDefaults(t *testing.T) {
	clearEnv(t, "CORE_DB_HOST", "CORE_DB_PORT", "CORE_DB_USER", "CORE_DB_APP_PASSWORD", "CORE_DB_NAME", "CORE_DB_SSLMODE")

	got := Postgres("CORE_DB", "core_app")
	if got.Host != "localhost" || got.Port != "5432" || got.User != "core_app" || got.Name != "scisie" || got.SSLMode != "disable" {
		t.Fatalf("Postgres por defecto = %+v", got)
	}
	if got.Password != "" {
		t.Errorf("Password por defecto = %q; se esperaba vacía", got.Password)
	}
}

func TestPostgresOverrides(t *testing.T) {
	t.Setenv("COMM_DB_HOST", "postgres.interno")
	t.Setenv("COMM_DB_PORT", "6432")
	t.Setenv("COMM_DB_USER", "comm_app")
	t.Setenv("COMM_DB_APP_PASSWORD", "secreto-de-prueba")
	t.Setenv("COMM_DB_NAME", "scisie_pruebas")
	t.Setenv("COMM_DB_SSLMODE", "require")

	got := Postgres("COMM_DB", "otro_usuario")
	if got.Host != "postgres.interno" || got.Port != "6432" || got.User != "comm_app" || got.Password != "secreto-de-prueba" || got.Name != "scisie_pruebas" || got.SSLMode != "require" {
		t.Fatalf("Postgres con variables = %+v", got)
	}
}

func TestCoreDBDefaults(t *testing.T) {
	clearEnv(t,
		"CORE_DB_HOST", "CORE_DB_PORT", "CORE_DB_NAME", "CORE_DB_SSLMODE",
		"CORE_DB_USER", "CORE_DB_APP_PASSWORD", "CORE_DB_OWNER_USER", "CORE_DB_OWNER_PASSWORD",
	)

	got := CoreDB()
	if got.Host != "localhost" || got.Port != "5432" || got.Name != "scisie" || got.SSLMode != "disable" {
		t.Fatalf("CoreDB por defecto = %+v", got)
	}
	if got.AppUser != "core_app" || got.AppPassword != "" {
		t.Errorf("credenciales de aplicación por defecto = %q/%q", got.AppUser, got.AppPassword)
	}
	if got.OwnerUser != "core_owner" || got.OwnerPassword != "" {
		t.Errorf("credenciales de propietario por defecto = %q/%q", got.OwnerUser, got.OwnerPassword)
	}
}

func TestCoreDBOverrides(t *testing.T) {
	t.Setenv("CORE_DB_HOST", "postgres.interno")
	t.Setenv("CORE_DB_PORT", "6432")
	t.Setenv("CORE_DB_NAME", "scisie_pruebas")
	t.Setenv("CORE_DB_SSLMODE", "require")
	t.Setenv("CORE_DB_USER", "otro_app")
	t.Setenv("CORE_DB_APP_PASSWORD", "secreto-app")
	t.Setenv("CORE_DB_OWNER_USER", "otro_owner")
	t.Setenv("CORE_DB_OWNER_PASSWORD", "secreto-owner")

	got := CoreDB()
	if got.Host != "postgres.interno" || got.Port != "6432" || got.Name != "scisie_pruebas" || got.SSLMode != "require" {
		t.Fatalf("CoreDB con variables = %+v", got)
	}
	if got.AppUser != "otro_app" || got.AppPassword != "secreto-app" {
		t.Errorf("credenciales de aplicación = %q/%q", got.AppUser, got.AppPassword)
	}
	if got.OwnerUser != "otro_owner" || got.OwnerPassword != "secreto-owner" {
		t.Errorf("credenciales de propietario = %q/%q", got.OwnerUser, got.OwnerPassword)
	}
}

func TestAuthzURL(t *testing.T) {
	clearEnv(t, "AUTHZ_URL")
	if got := AuthzURL(); got != "http://localhost:8101" {
		t.Fatalf("AuthzURL por defecto = %q", got)
	}
	t.Setenv("AUTHZ_URL", "http://authz.interno:8101/")
	if got := AuthzURL(); got != "http://authz.interno:8101/" {
		t.Fatalf("AuthzURL con variable = %q", got)
	}
}

func TestS3Defaults(t *testing.T) {
	clearEnv(t, "CORE_S3_ENDPOINT", "CORE_S3_REGION", "CORE_S3_ACCESS_KEY", "CORE_S3_SECRET_KEY", "CORE_S3_BUCKET", "CORE_S3_USE_PATH_STYLE")

	got := S3("CORE_S3", "core-media")
	if got.Endpoint != "http://localhost:9000" || got.Region != "us-east-1" || got.Bucket != "core-media" {
		t.Fatalf("S3 por defecto = %+v", got)
	}
	if got.AccessKey != "" || got.SecretKey != "" {
		t.Errorf("credenciales por defecto no deben estar definidas: %+v", got)
	}
	if !got.UsePathStyle {
		t.Errorf("UsePathStyle por defecto = %v; se esperaba true", got.UsePathStyle)
	}
}

func TestS3Overrides(t *testing.T) {
	t.Setenv("CORE_S3_ENDPOINT", "http://minio.interno:9000")
	t.Setenv("CORE_S3_REGION", "sa-east-1")
	t.Setenv("CORE_S3_ACCESS_KEY", "clave-de-prueba")
	t.Setenv("CORE_S3_SECRET_KEY", "secreto-de-prueba")
	t.Setenv("CORE_S3_BUCKET", "otro-bucket")
	t.Setenv("CORE_S3_USE_PATH_STYLE", "false")

	got := S3("CORE_S3", "core-media")
	if got.Endpoint != "http://minio.interno:9000" || got.Region != "sa-east-1" || got.AccessKey != "clave-de-prueba" || got.SecretKey != "secreto-de-prueba" || got.Bucket != "otro-bucket" {
		t.Fatalf("S3 con variables = %+v", got)
	}
	if got.UsePathStyle {
		t.Errorf("UsePathStyle = %v; se esperaba false", got.UsePathStyle)
	}
}

func TestAuthzS3Defaults(t *testing.T) {
	clearEnv(t, "AUTHZ_S3_ENDPOINT", "AUTHZ_S3_REGION", "AUTHZ_S3_ACCESS_KEY", "AUTHZ_S3_SECRET_KEY", "AUTHZ_S3_BUCKET", "AUTHZ_S3_USE_PATH_STYLE")

	got := AuthzS3()
	if got.Endpoint != "http://localhost:9000" || got.Region != "us-east-1" || got.Bucket != "avatars" || !got.UsePathStyle {
		t.Fatalf("AuthzS3 por defecto = %+v", got)
	}
	if got.AccessKey != "" || got.SecretKey != "" {
		t.Errorf("credenciales por defecto no deben estar definidas: %+v", got)
	}
}

func TestAuthzS3Overrides(t *testing.T) {
	t.Setenv("AUTHZ_S3_ENDPOINT", "http://minio.interno:9000")
	t.Setenv("AUTHZ_S3_REGION", "sa-east-1")
	t.Setenv("AUTHZ_S3_ACCESS_KEY", "clave-de-prueba")
	t.Setenv("AUTHZ_S3_SECRET_KEY", "secreto-de-prueba")
	t.Setenv("AUTHZ_S3_BUCKET", "avatares-prueba")
	t.Setenv("AUTHZ_S3_USE_PATH_STYLE", "false")

	got := AuthzS3()
	if got.Endpoint != "http://minio.interno:9000" || got.Region != "sa-east-1" || got.AccessKey != "clave-de-prueba" || got.SecretKey != "secreto-de-prueba" || got.Bucket != "avatares-prueba" {
		t.Fatalf("AuthzS3 con variables = %+v", got)
	}
	if got.UsePathStyle {
		t.Errorf("UsePathStyle = %v; se esperaba false", got.UsePathStyle)
	}
}

func TestNATSDefaults(t *testing.T) {
	clearEnv(t, "NATS_URL", "NATS_USER", "NATS_PASSWORD")

	got := NATS()
	if got.URL != "nats://localhost:4222" {
		t.Errorf("URL = %q", got.URL)
	}
	if got.User != "" || got.Password != "" {
		t.Errorf("credenciales por defecto no deben estar definidas: %+v", got)
	}
}

func TestNATSOverrides(t *testing.T) {
	t.Setenv("NATS_URL", "nats://nats.interno:4222")
	t.Setenv("NATS_USER", "scisie")
	t.Setenv("NATS_PASSWORD", "secreto-de-prueba")

	got := NATS()
	if got.URL != "nats://nats.interno:4222" || got.User != "scisie" || got.Password != "secreto-de-prueba" {
		t.Fatalf("NATS con variables = %+v", got)
	}
}

func TestSMTPDefaults(t *testing.T) {
	clearEnv(t, "COMM_SMTP_HOST", "COMM_SMTP_PORT", "COMM_SMTP_USER", "COMM_SMTP_PASSWORD", "COMM_SMTP_FROM", "COMM_SMTP_TLS_MODE")

	got := SMTP("COMM_SMTP")
	if got.Host != "localhost" || got.Port != "1025" || got.From != "SCISIE <no-reply@scisie.local>" || got.TLSMode != "danger-insecure" {
		t.Fatalf("SMTP por defecto = %+v", got)
	}
	if got.User != "" || got.Password != "" {
		t.Errorf("credenciales por defecto no deben estar definidas: %+v", got)
	}
}

func TestSMTPOverrides(t *testing.T) {
	t.Setenv("MAIL_SMTP_HOST", "smtp.interno")
	t.Setenv("MAIL_SMTP_PORT", "587")
	t.Setenv("MAIL_SMTP_USER", "usuario-prueba")
	t.Setenv("MAIL_SMTP_PASSWORD", "secreto-de-prueba")
	t.Setenv("MAIL_SMTP_FROM", "SCISIE <avisos@ejemplo.test>")
	t.Setenv("MAIL_SMTP_TLS_MODE", "starttls")

	got := SMTP("MAIL_SMTP")
	if got.Host != "smtp.interno" || got.Port != "587" || got.User != "usuario-prueba" || got.Password != "secreto-de-prueba" || got.From != "SCISIE <avisos@ejemplo.test>" || got.TLSMode != "starttls" {
		t.Fatalf("SMTP con variables = %+v", got)
	}
}

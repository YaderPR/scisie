// Package config centraliza la lectura de variables de entorno.
package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// String devuelve el valor de la variable de entorno o el valor por defecto
// si la variable no existe o está vacía.
func String(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

// Address devuelve la dirección de escucha de un servicio. El valor puede
// indicarse como ":8081" o "0.0.0.0:8081"; no se antepone ":" para no ocultar
// la dirección real en la documentación y los logs.
func Address(key, fallback string) string {
	return String(key, fallback)
}

// Duration lee una duración en formato Go (por ejemplo "15s", "24h"). Si la
// variable falta o no es válida devuelve fallback. Se usa para los intervalos
// del planificador de alertas, del relay de outbox y del worker SMTP.
func Duration(key string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(raw)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

// InternalAPIToken devuelve el token compartido que autentica las llamadas
// internas entre servicios. Si está vacío, los endpoints /internal fallan
// cerrados.
func InternalAPIToken() string {
	return String("INTERNAL_API_TOKEN", "")
}

// AppPublicURL devuelve la URL pública del frontend usada para construir los
// enlaces de los correos y notificaciones (por ejemplo http://localhost:5173).
func AppPublicURL() string {
	return strings.TrimRight(String("APP_PUBLIC_URL", "http://localhost:5173"), "/")
}

// RauthyConfig agrupa la configuración necesaria para conectarse al IdP Rauthy.
type RauthyConfig struct {
	Issuer   string
	JWKSURL  string
	ClientID string
	// AdminURL es la URL base de la Admin API de Rauthy; por defecto
	// coincide con el issuer OIDC.
	AdminURL string
	// APIKey es la clave de la Admin API con formato "<nombre>$<secreto>".
	// Solo authz-service la usa; nunca debe exponerse al frontend ni registrarse.
	APIKey string
}

// Rauth devuelve la configuración de Rauthy leída desde variables de entorno.
// Si alguna variable no está definida, se usa un valor por defecto adecuado para
// desarrollo local.
func Rauth() RauthyConfig {
	issuer := String("RAUTHY_ISSUER", "http://localhost:8100/auth/v1/")
	return RauthyConfig{
		Issuer:   issuer,
		JWKSURL:  String("RAUTHY_JWKS_URL", "http://localhost:8100/auth/v1/oidc/certs"),
		ClientID: String("RAUTHY_CLIENT_ID", "scisie-frontend"),
		AdminURL: String("RAUTHY_ADMIN_URL", strings.TrimRight(issuer, "/")),
		APIKey:   String("RAUTHY_API_KEY", ""),
	}
}

// InitialAdminEmail devuelve el correo de la cuenta que, al sincronizarse por
// primera vez desde Rauthy, recibe el rol administrador. Si no se define
// AUTHZ_INITIAL_ADMIN_EMAIL se usa RAUTHY_ADMIN_EMAIL y, por defecto, la cuenta
// de administración local conocida.
func InitialAdminEmail() string {
	if email := String("AUTHZ_INITIAL_ADMIN_EMAIL", ""); email != "" {
		return strings.ToLower(email)
	}
	if email := String("RAUTHY_ADMIN_EMAIL", ""); email != "" {
		return strings.ToLower(email)
	}
	return "admin@scisie.local"
}

// AuthzDBConfig agrupa la configuración de la base de datos de authz-service.
// AppUser es el usuario limitado para las consultas; OwnerUser es el
// propietario del esquema y solo se usa para aplicar migraciones goose.
type AuthzDBConfig struct {
	Host          string
	Port          string
	Name          string
	SSLMode       string
	AppUser       string
	AppPassword   string
	OwnerUser     string
	OwnerPassword string
}

// AuthzDB lee la configuración PostgreSQL de authz-service desde el entorno.
func AuthzDB() AuthzDBConfig {
	return AuthzDBConfig{
		Host:          String("AUTHZ_DB_HOST", "localhost"),
		Port:          String("AUTHZ_DB_PORT", "5432"),
		Name:          String("AUTHZ_DB_NAME", "scisie"),
		SSLMode:       String("AUTHZ_DB_SSLMODE", "disable"),
		AppUser:       String("AUTHZ_DB_USER", "authz_app"),
		AppPassword:   String("AUTHZ_DB_APP_PASSWORD", ""),
		OwnerUser:     String("AUTHZ_DB_OWNER_USER", "authz_owner"),
		OwnerPassword: String("AUTHZ_DB_OWNER_PASSWORD", ""),
	}
}

// CoreDBConfig agrupa la configuración de la base de datos de core-api.
// AppUser es el usuario limitado para las consultas; OwnerUser es el
// propietario del esquema y solo se usa para aplicar migraciones goose.
type CoreDBConfig struct {
	Host          string
	Port          string
	Name          string
	SSLMode       string
	AppUser       string
	AppPassword   string
	OwnerUser     string
	OwnerPassword string
}

// CoreDB lee la configuración PostgreSQL de core-api desde el entorno.
func CoreDB() CoreDBConfig {
	return CoreDBConfig{
		Host:          String("CORE_DB_HOST", "localhost"),
		Port:          String("CORE_DB_PORT", "5432"),
		Name:          String("CORE_DB_NAME", "scisie"),
		SSLMode:       String("CORE_DB_SSLMODE", "disable"),
		AppUser:       String("CORE_DB_USER", "core_app"),
		AppPassword:   String("CORE_DB_APP_PASSWORD", ""),
		OwnerUser:     String("CORE_DB_OWNER_USER", "core_owner"),
		OwnerPassword: String("CORE_DB_OWNER_PASSWORD", ""),
	}
}

// CommDBConfig agrupa la configuración de la base de datos de
// communication-service. AppUser es el usuario limitado; OwnerUser solo se
// usa para aplicar migraciones goose.
type CommDBConfig struct {
	Host          string
	Port          string
	Name          string
	SSLMode       string
	AppUser       string
	AppPassword   string
	OwnerUser     string
	OwnerPassword string
}

// CommDB lee la configuración PostgreSQL de communication-service desde el
// entorno (COMM_DB_HOST, COMM_DB_PORT, COMM_DB_NAME, COMM_DB_APP_PASSWORD...).
func CommDB() CommDBConfig {
	return CommDBConfig{
		Host:          String("COMM_DB_HOST", "localhost"),
		Port:          String("COMM_DB_PORT", "5432"),
		Name:          String("COMM_DB_NAME", "scisie"),
		SSLMode:       String("COMM_DB_SSLMODE", "disable"),
		AppUser:       String("COMM_DB_USER", "comm_app"),
		AppPassword:   String("COMM_DB_APP_PASSWORD", ""),
		OwnerUser:     String("COMM_DB_OWNER_USER", "comm_owner"),
		OwnerPassword: String("COMM_DB_OWNER_PASSWORD", ""),
	}
}

// CoreURL devuelve la URL base interna de core-api, usada por
// communication-service para validar el vínculo de un hilo con un equipo.
func CoreURL() string {
	return String("CORE_URL", "http://localhost:8102")
}

// AuthzURL devuelve la URL base interna de authz-service, usada por otros
// servicios para resolver estado y permisos del usuario autenticado.
func AuthzURL() string {
	return String("AUTHZ_URL", "http://localhost:8101")
}

// Bool devuelve el valor booleano de una variable de entorno. Si no existe,
// está vacía o no es un booleano válido, devuelve fallback.
func Bool(key string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

// PostgresConfig agrupa la configuración de conexión a PostgreSQL.
type PostgresConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

// Postgres lee la configuración de PostgreSQL con el prefijo indicado.
// Por ejemplo, con "CORE_DB" lee CORE_DB_HOST, CORE_DB_PORT, CORE_DB_USER,
// CORE_DB_APP_PASSWORD, CORE_DB_NAME y CORE_DB_SSLMODE. La contraseña usa el
// nombre de las variables que genera la infraestructura de Docker Compose.
func Postgres(prefix, defaultUser string) PostgresConfig {
	return PostgresConfig{
		Host:     String(prefix+"_HOST", "localhost"),
		Port:     String(prefix+"_PORT", "5432"),
		User:     String(prefix+"_USER", defaultUser),
		Password: String(prefix+"_APP_PASSWORD", ""),
		Name:     String(prefix+"_NAME", "scisie"),
		SSLMode:  String(prefix+"_SSLMODE", "disable"),
	}
}

// S3Config agrupa la configuración de acceso a un bucket compatible con S3.
type S3Config struct {
	Endpoint     string
	Region       string
	AccessKey    string
	SecretKey    string
	Bucket       string
	UsePathStyle bool
}

// S3 lee la configuración S3/MinIO con el prefijo indicado. Por ejemplo, con
// "CORE_S3" lee CORE_S3_ENDPOINT, CORE_S3_REGION, CORE_S3_ACCESS_KEY,
// CORE_S3_SECRET_KEY, CORE_S3_BUCKET y CORE_S3_USE_PATH_STYLE.
func S3(prefix, defaultBucket string) S3Config {
	return S3Config{
		Endpoint:     String(prefix+"_ENDPOINT", "http://localhost:9000"),
		Region:       String(prefix+"_REGION", "us-east-1"),
		AccessKey:    String(prefix+"_ACCESS_KEY", ""),
		SecretKey:    String(prefix+"_SECRET_KEY", ""),
		Bucket:       String(prefix+"_BUCKET", defaultBucket),
		UsePathStyle: Bool(prefix+"_USE_PATH_STYLE", true),
	}
}

// AuthzS3 devuelve la configuración del bucket de avatares de authz-service.
// Lee AUTHZ_S3_ENDPOINT, AUTHZ_S3_REGION, AUTHZ_S3_ACCESS_KEY,
// AUTHZ_S3_SECRET_KEY, AUTHZ_S3_BUCKET y AUTHZ_S3_USE_PATH_STYLE.
func AuthzS3() S3Config {
	return S3("AUTHZ_S3", "avatars")
}

// NATSConfig agrupa la configuración de conexión a NATS JetStream.
type NATSConfig struct {
	URL      string
	User     string
	Password string
}

// NATS lee la configuración de NATS desde variables de entorno compartidas
// por los servicios que publican o consumen eventos.
func NATS() NATSConfig {
	return NATSConfig{
		URL:      String("NATS_URL", "nats://localhost:4222"),
		User:     String("NATS_USER", ""),
		Password: String("NATS_PASSWORD", ""),
	}
}

// SMTPConfig agrupa la configuración de envío de correo.
type SMTPConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	From     string
	TLSMode  string
}

// SMTP lee la configuración SMTP con el prefijo indicado. Por ejemplo, con
// "COMM_SMTP" lee COMM_SMTP_HOST, COMM_SMTP_PORT, COMM_SMTP_USER,
// COMM_SMTP_PASSWORD, COMM_SMTP_FROM y COMM_SMTP_TLS_MODE.
func SMTP(prefix string) SMTPConfig {
	return SMTPConfig{
		Host:     String(prefix+"_HOST", "localhost"),
		Port:     String(prefix+"_PORT", "1025"),
		User:     String(prefix+"_USER", ""),
		Password: String(prefix+"_PASSWORD", ""),
		From:     String(prefix+"_FROM", "SCISIE <no-reply@scisie.local>"),
		TLSMode:  String(prefix+"_TLS_MODE", "danger-insecure"),
	}
}

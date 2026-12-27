// Package config centraliza la lectura de variables de entorno.
package config

import (
	"os"
	"strconv"
	"strings"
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

// RauthyConfig agrupa la configuración necesaria para conectarse al IdP Rauthy.
type RauthyConfig struct {
	Issuer   string
	JWKSURL  string
	ClientID string
}

// Rauth devuelve la configuración de Rauthy leída desde variables de entorno.
// Si alguna variable no está definida, se usa un valor por defecto adecuado para
// desarrollo local.
func Rauth() RauthyConfig {
	return RauthyConfig{
		Issuer:   String("RAUTHY_ISSUER", "http://localhost:8100/auth/v1/"),
		JWKSURL:  String("RAUTHY_JWKS_URL", "http://localhost:8100/auth/v1/oidc/certs"),
		ClientID: String("RAUTHY_CLIENT_ID", "scisie-frontend"),
	}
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

// Package postgres centraliza la conexión a PostgreSQL y la ejecución de
// migraciones goose embebidas para los servicios de SCISIE.
package postgres

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// Config agrupa los datos de conexión a PostgreSQL para un usuario concreto.
type Config struct {
	Host     string
	Port     string
	Name     string
	SSLMode  string
	User     string
	Password string
}

func (c Config) validate() error {
	if strings.TrimSpace(c.Host) == "" ||
		strings.TrimSpace(c.Port) == "" ||
		strings.TrimSpace(c.Name) == "" ||
		strings.TrimSpace(c.User) == "" {
		return fmt.Errorf("configuración PostgreSQL incompleta")
	}
	if strings.TrimSpace(c.Password) == "" {
		return fmt.Errorf("falta la contraseña de PostgreSQL para el usuario %q", c.User)
	}
	return nil
}

func (c Config) dsn(extra url.Values) string {
	query := url.Values{}
	if c.SSLMode != "" {
		query.Set("sslmode", c.SSLMode)
	}
	for key, values := range extra {
		for _, value := range values {
			query.Set(key, value)
		}
	}

	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.User, c.Password),
		Host:     net.JoinHostPort(c.Host, c.Port),
		Path:     "/" + c.Name,
		RawQuery: query.Encode(),
	}
	return u.String()
}

// Pool abre un pool pgxpool y comprueba la conexión antes de devolverlo.
func Pool(ctx context.Context, cfg Config) (*pgxpool.Pool, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	poolCfg, err := pgxpool.ParseConfig(cfg.dsn(nil))
	if err != nil {
		return nil, fmt.Errorf("no se pudo interpretar la configuración de PostgreSQL: %w", err)
	}
	poolCfg.MaxConns = 10
	poolCfg.MinConns = 0
	poolCfg.MaxConnIdleTime = 5 * time.Minute
	poolCfg.HealthCheckPeriod = 30 * time.Second

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("no se pudo crear el pool de PostgreSQL: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("no se pudo conectar con PostgreSQL: %w", err)
	}

	return pool, nil
}

// Migrate aplica las migraciones embebidas de un servicio usando el rol
// propietario del esquema indicado. El historial de goose vive dentro de ese
// esquema para no depender de privilegios sobre el esquema public.
func Migrate(ctx context.Context, cfg Config, schema string, migrations embed.FS, dir string) error {
	if err := cfg.validate(); err != nil {
		return err
	}
	if !isValidSchema(schema) {
		return fmt.Errorf("esquema de migraciones inválido: %q", schema)
	}

	query := url.Values{}
	query.Set("search_path", schema)
	db, err := sql.Open("pgx", cfg.dsn(query))
	if err != nil {
		return fmt.Errorf("no se pudo abrir la conexión de migraciones: %w", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	migrateCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if _, err := db.ExecContext(migrateCtx, "SET search_path TO "+schema+", public"); err != nil {
		return fmt.Errorf("no se pudo fijar el search_path de migraciones: %w", err)
	}

	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("dialecto goose inválido: %w", err)
	}
	goose.SetBaseFS(migrations)

	if err := goose.UpContext(migrateCtx, db, dir); err != nil {
		return fmt.Errorf("fallaron las migraciones de %s: %w", dir, err)
	}

	return nil
}

// isValidSchema admite solo identificadores simples en minúsculas para evitar
// inyectar SQL al componer el search_path.
func isValidSchema(schema string) bool {
	if schema == "" {
		return false
	}
	for _, r := range schema {
		if (r < 'a' || r > 'z') && r != '_' {
			return false
		}
	}
	return true
}

package main

import (
	"context"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	"scisie/backend/internal/authz"
	platformauth "scisie/backend/internal/platform/auth"
	"scisie/backend/internal/platform/config"
	"scisie/backend/internal/platform/httpserver"
	"scisie/backend/internal/platform/logging"
	"scisie/backend/internal/platform/postgres"
	"scisie/backend/internal/platform/rauthy"
	authzmigrations "scisie/backend/migrations/authz"
)

func main() {
	logger := logging.New("authz-service")

	rauthyConfig := config.Rauth()
	validator, err := platformauth.NewValidator(platformauth.Config{
		Issuer:   rauthyConfig.Issuer,
		JWKSURL:  rauthyConfig.JWKSURL,
		Audience: rauthyConfig.ClientID,
	})
	if err != nil {
		logger.Error("configuración OIDC inválida", "error", err)
		os.Exit(1)
	}

	dbConfig := config.AuthzDB()

	migrationCtx, cancelMigration := context.WithTimeout(context.Background(), 30*time.Second)
	err = postgres.Migrate(migrationCtx, postgres.Config{
		Host:     dbConfig.Host,
		Port:     dbConfig.Port,
		Name:     dbConfig.Name,
		SSLMode:  dbConfig.SSLMode,
		User:     dbConfig.OwnerUser,
		Password: dbConfig.OwnerPassword,
	}, authzmigrations.Files, "sql")
	cancelMigration()
	if err != nil {
		logger.Error("no se pudieron aplicar las migraciones del esquema authz", "error", err)
		os.Exit(1)
	}

	poolCtx, cancelPool := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := postgres.Pool(poolCtx, postgres.Config{
		Host:     dbConfig.Host,
		Port:     dbConfig.Port,
		Name:     dbConfig.Name,
		SSLMode:  dbConfig.SSLMode,
		User:     dbConfig.AppUser,
		Password: dbConfig.AppPassword,
	})
	cancelPool()
	if err != nil {
		logger.Error("no se pudo abrir el pool de PostgreSQL", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	rauthyClient, err := rauthy.NewClient(rauthyConfig.AdminURL, rauthyConfig.APIKey, nil)
	if err != nil {
		logger.Error("configuración de la Admin API de Rauthy inválida", "error", err)
		os.Exit(1)
	}

	service := authz.NewService(pool, rauthyClient, config.InitialAdminEmail(), logger)

	logger.Info("validador JWT configurado",
		"issuer", rauthyConfig.Issuer,
		"jwks_url", rauthyConfig.JWKSURL,
		"audience", rauthyConfig.ClientID,
	)
	logger.Info("esquema authz migrado y conectado",
		"db_host", dbConfig.Host,
		"db_name", dbConfig.Name,
	)

	register := func(router *gin.Engine) {
		authz.RegisterRoutes(router, validator, service, logger)
	}
	if err := httpserver.Run(config.Address("AUTHZ_ADDR", ":8101"), logger, register); err != nil {
		logger.Error("el servicio terminó con error", "error", err)
		os.Exit(1)
	}
}

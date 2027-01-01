package main

import (
	"context"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	"scisie/backend/internal/core"
	platformauth "scisie/backend/internal/platform/auth"
	platformauthz "scisie/backend/internal/platform/authz"
	"scisie/backend/internal/platform/config"
	"scisie/backend/internal/platform/httpserver"
	"scisie/backend/internal/platform/logging"
	"scisie/backend/internal/platform/natsbus"
	"scisie/backend/internal/platform/postgres"
	coremigrations "scisie/backend/migrations/core"
)

func main() {
	logger := logging.New("core-api")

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

	dbConfig := config.CoreDB()

	migrationCtx, cancelMigration := context.WithTimeout(context.Background(), 30*time.Second)
	err = postgres.Migrate(migrationCtx, postgres.Config{
		Host:     dbConfig.Host,
		Port:     dbConfig.Port,
		Name:     dbConfig.Name,
		SSLMode:  dbConfig.SSLMode,
		User:     dbConfig.OwnerUser,
		Password: dbConfig.OwnerPassword,
	}, "core", coremigrations.Files, "sql")
	cancelMigration()
	if err != nil {
		logger.Error("no se pudieron aplicar las migraciones del esquema core", "error", err)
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

	authzURL := config.AuthzURL()
	authorizer, err := platformauthz.NewClient(platformauthz.Config{BaseURL: authzURL})
	if err != nil {
		logger.Error("configuración de authz-service inválida", "error", err)
		os.Exit(1)
	}

	service := core.NewService(pool, logger)
	alertService := core.NewAlertService(pool, logger)

	s3Config := config.S3("CORE_S3", "core-media")
	natsConfig := config.NATS()
	internalToken := config.InternalAPIToken()
	alertInterval := config.Duration("CORE_ALERTAS_INTERVALO", 24*time.Hour)
	outboxInterval := config.Duration("CORE_OUTBOX_INTERVALO", 5*time.Second)
	logger.Info("configuración cargada",
		"db_host", dbConfig.Host,
		"db_port", dbConfig.Port,
		"db_name", dbConfig.Name,
		"db_user", dbConfig.AppUser,
		"authz_url", authzURL,
		"s3_endpoint", s3Config.Endpoint,
		"s3_region", s3Config.Region,
		"s3_bucket", s3Config.Bucket,
		"nats_user", natsConfig.User,
		"alertas_intervalo", alertInterval.String(),
		"outbox_intervalo", outboxInterval.String(),
		"internal_token_configurado", internalToken != "",
	)
	logger.Info("esquema core migrado y conectado",
		"db_host", dbConfig.Host,
		"db_name", dbConfig.Name,
	)

	publisher := core.NewNATSPublisher(natsbus.Config{
		URL:      natsConfig.URL,
		User:     natsConfig.User,
		Password: natsConfig.Password,
	}, "scisie-core-api")
	scheduler := core.NewAlertScheduler(alertService, alertInterval, logger)
	relay := core.NewOutboxRelay(pool, publisher, outboxInterval, logger)
	bgCtx := context.Background()
	go scheduler.Run(bgCtx)
	go relay.Run(bgCtx)

	register := func(router *gin.Engine) {
		core.RegisterRoutes(router, validator, authorizer, service, service, service, logger)
		core.RegisterAlertRoutes(router, validator, authorizer, alertService, logger)
		core.RegisterInternalRoutes(router, service, internalToken, logger)
	}
	if err := httpserver.Run(config.Address("CORE_ADDR", ":8102"), logger, register); err != nil {
		logger.Error("el servicio terminó con error", "error", err)
		os.Exit(1)
	}
}

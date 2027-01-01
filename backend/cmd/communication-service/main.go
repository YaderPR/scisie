package main

import (
	"context"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	"scisie/backend/internal/communications"
	platformauth "scisie/backend/internal/platform/auth"
	platformauthz "scisie/backend/internal/platform/authz"
	"scisie/backend/internal/platform/config"
	"scisie/backend/internal/platform/httpserver"
	"scisie/backend/internal/platform/logging"
	"scisie/backend/internal/platform/natsbus"
	"scisie/backend/internal/platform/postgres"
	communicationsmigrations "scisie/backend/migrations/communications"
)

func main() {
	logger := logging.New("communication-service")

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

	dbConfig := config.CommDB()
	migrationCtx, cancelMigration := context.WithTimeout(context.Background(), 30*time.Second)
	err = postgres.Migrate(migrationCtx, postgres.Config{
		Host:     dbConfig.Host,
		Port:     dbConfig.Port,
		Name:     dbConfig.Name,
		SSLMode:  dbConfig.SSLMode,
		User:     dbConfig.OwnerUser,
		Password: dbConfig.OwnerPassword,
	}, "communications", communicationsmigrations.Files, "sql")
	cancelMigration()
	if err != nil {
		logger.Error("no se pudieron aplicar las migraciones del esquema communications", "error", err)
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
	coreURL := config.CoreURL()
	authorizer, err := platformauthz.NewClient(platformauthz.Config{BaseURL: authzURL})
	if err != nil {
		logger.Error("configuración de authz-service inválida", "error", err)
		os.Exit(1)
	}

	natsConfig := config.NATS()
	smtpConfig := config.SMTP("COMM_SMTP")
	internalToken := config.InternalAPIToken()
	appBaseURL := config.AppPublicURL()
	emailInterval := config.Duration("COMM_CORREO_INTERVALO", 5*time.Second)

	authzClient, err := communications.NewHTTPAuthzClient(authzURL, internalToken, nil)
	if err != nil {
		logger.Error("cliente interno de authz inválido", "error", err)
		os.Exit(1)
	}
	coreClient, err := communications.NewHTTPCoreClient(coreURL, internalToken, nil)
	if err != nil {
		logger.Error("cliente interno de core inválido", "error", err)
		os.Exit(1)
	}

	repo := communications.NewRepository(pool)
	service := communications.NewService(repo, authzClient, coreClient, appBaseURL, logger)
	mailer := communications.NewSMTPMailer(
		smtpConfig.Host, smtpConfig.Port, smtpConfig.User, smtpConfig.Password,
		smtpConfig.From, smtpConfig.TLSMode,
	)
	worker := communications.NewEmailWorker(repo, mailer, emailInterval, logger)
	consumer := communications.NewAlertConsumer(natsbus.Config{
		URL:      natsConfig.URL,
		User:     natsConfig.User,
		Password: natsConfig.Password,
	}, service, logger)

	logger.Info("configuración cargada",
		"db_host", dbConfig.Host,
		"db_port", dbConfig.Port,
		"db_name", dbConfig.Name,
		"db_user", dbConfig.AppUser,
		"authz_url", authzURL,
		"core_url", coreURL,
		"nats_url", natsConfig.URL,
		"nats_user", natsConfig.User,
		"smtp_host", smtpConfig.Host,
		"smtp_port", smtpConfig.Port,
		"smtp_from", smtpConfig.From,
		"smtp_tls_mode", smtpConfig.TLSMode,
		"correo_intervalo", emailInterval.String(),
		"app_public_url", appBaseURL,
		"internal_token_configurado", internalToken != "",
	)
	logger.Info("esquema communications migrado y conectado",
		"db_host", dbConfig.Host,
		"db_name", dbConfig.Name,
	)

	bgCtx, cancelBackground := context.WithCancel(context.Background())
	defer cancelBackground()
	go worker.Run(bgCtx)
	go consumer.Run(bgCtx)

	register := func(router *gin.Engine) {
		communications.RegisterRoutes(router, validator, authorizer, service, logger)
	}
	if err := httpserver.Run(config.Address("COMM_ADDR", ":8103"), logger, register); err != nil {
		cancelBackground()
		logger.Error("el servicio terminó con error", "error", err)
		os.Exit(1)
	}
}

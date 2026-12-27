package main

import (
	"os"

	"scisie/backend/internal/communications"
	"scisie/backend/internal/platform/config"
	"scisie/backend/internal/platform/httpserver"
	"scisie/backend/internal/platform/logging"
)

func main() {
	logger := logging.New("communication-service")

	dbConfig := config.Postgres("COMM_DB", "comm_app")
	natsConfig := config.NATS()
	smtpConfig := config.SMTP("COMM_SMTP")
	logger.Info("configuración cargada",
		"db_host", dbConfig.Host,
		"db_port", dbConfig.Port,
		"db_name", dbConfig.Name,
		"db_user", dbConfig.User,
		"nats_user", natsConfig.User,
		"smtp_host", smtpConfig.Host,
		"smtp_port", smtpConfig.Port,
		"smtp_from", smtpConfig.From,
		"smtp_tls_mode", smtpConfig.TLSMode,
	)

	if err := httpserver.Run(config.Address("COMM_ADDR", ":8103"), logger, communications.RegisterRoutes); err != nil {
		logger.Error("el servicio terminó con error", "error", err)
		os.Exit(1)
	}
}

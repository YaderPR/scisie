package main

import (
	"os"

	"scisie/backend/internal/core"
	"scisie/backend/internal/platform/config"
	"scisie/backend/internal/platform/httpserver"
	"scisie/backend/internal/platform/logging"
)

func main() {
	logger := logging.New("core-api")

	dbConfig := config.Postgres("CORE_DB", "core_app")
	s3Config := config.S3("CORE_S3", "core-media")
	natsConfig := config.NATS()
	logger.Info("configuración cargada",
		"db_host", dbConfig.Host,
		"db_port", dbConfig.Port,
		"db_name", dbConfig.Name,
		"db_user", dbConfig.User,
		"s3_endpoint", s3Config.Endpoint,
		"s3_region", s3Config.Region,
		"s3_bucket", s3Config.Bucket,
		"nats_user", natsConfig.User,
	)

	if err := httpserver.Run(config.Address("CORE_ADDR", ":8102"), logger, core.RegisterRoutes); err != nil {
		logger.Error("el servicio terminó con error", "error", err)
		os.Exit(1)
	}
}

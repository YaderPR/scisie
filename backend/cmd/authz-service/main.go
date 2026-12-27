package main

import (
	"os"

	"scisie/backend/internal/authz"
	"scisie/backend/internal/platform/config"
	"scisie/backend/internal/platform/httpserver"
	"scisie/backend/internal/platform/logging"
)

func main() {
	logger := logging.New("authz-service")

	if err := httpserver.Run(config.Address("AUTHZ_ADDR", ":8101"), logger, authz.RegisterRoutes); err != nil {
		logger.Error("el servicio terminó con error", "error", err)
		os.Exit(1)
	}
}

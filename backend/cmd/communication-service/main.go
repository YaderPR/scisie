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

	if err := httpserver.Run(config.Address("COMM_ADDR", ":8103"), logger, communications.RegisterRoutes); err != nil {
		logger.Error("el servicio terminó con error", "error", err)
		os.Exit(1)
	}
}

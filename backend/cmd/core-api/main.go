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

	if err := httpserver.Run(config.Address("CORE_ADDR", ":8102"), logger, core.RegisterRoutes); err != nil {
		logger.Error("el servicio terminó con error", "error", err)
		os.Exit(1)
	}
}

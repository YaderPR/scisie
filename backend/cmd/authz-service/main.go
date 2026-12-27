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

	// Cargar configuración de Rauthy (aún no se usa para validar firmas, pero
	// deja la estructura lista para la siguiente rebanada).
	rauthyConfig := config.Rauth()
	logger.Info("configuración de Rauthy cargada",
		"issuer", rauthyConfig.Issuer,
		"jwks_url", rauthyConfig.JWKSURL,
		"client_id", rauthyConfig.ClientID,
	)

	if err := httpserver.Run(config.Address("AUTHZ_ADDR", ":8101"), logger, authz.RegisterRoutes); err != nil {
		logger.Error("el servicio terminó con error", "error", err)
		os.Exit(1)
	}
}

package main

import (
	"os"

	"github.com/gin-gonic/gin"

	"scisie/backend/internal/authz"
	platformauth "scisie/backend/internal/platform/auth"
	"scisie/backend/internal/platform/config"
	"scisie/backend/internal/platform/httpserver"
	"scisie/backend/internal/platform/logging"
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

	logger.Info("validador JWT configurado",
		"issuer", rauthyConfig.Issuer,
		"jwks_url", rauthyConfig.JWKSURL,
		"audience", rauthyConfig.ClientID,
	)

	register := func(router *gin.Engine) {
		authz.RegisterRoutes(router, validator)
	}
	if err := httpserver.Run(config.Address("AUTHZ_ADDR", ":8101"), logger, register); err != nil {
		logger.Error("el servicio terminó con error", "error", err)
		os.Exit(1)
	}
}

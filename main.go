package main

import (
	"fmt"

	"nance/core"
	"nance/util/logger"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
)

// @title Nance
// @version 1.0.0
//
// @securityDefinitions.apiKey Bearer Auth
// @in header
// @name Authorization
func main() {
	lifespan()

	logger.Log.Info(fmt.Sprintf("Application listening on http://localhost:%d", core.Config.App.Port))

	core.Router.Listen(fmt.Sprintf(":%d", core.Config.App.Port), fiber.ListenConfig{
		DisableStartupMessage: true,
	})
}

func lifespan() {
	var err error

	err = godotenv.Load()
	if err != nil {
		fmt.Println(".env file not found")
	}

	core.LoadConfig()
	core.LoadRouter()
	logger.LoadLogger()
}

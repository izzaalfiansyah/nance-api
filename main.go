package main

import (
	"fmt"

	"nance/core"
	"nance/util"

	"github.com/gofiber/fiber/v3"
)

// @title Nance
// @version 1.0.0
//
// @securityDefinitions.apiKey Bearer Auth
// @in header
// @name Authorization
func main() {
	util.Lifespan()

	core.Router.Listen(fmt.Sprintf(":%d", core.Config.App.Port), fiber.ListenConfig{
		DisableStartupMessage: true,
	})
}

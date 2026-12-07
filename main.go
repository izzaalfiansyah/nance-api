package main

import (
	"fmt"

	"nance/core"
	"nance/util"

	"github.com/gofiber/fiber/v3"
)

// @title Nance
// @version 1.0.0
func main() {
	lifespan()

	util.Log.Info(fmt.Sprintf("Application listening on http://localhost:%d", core.Config.App.Port))

	core.Router.Listen(fmt.Sprintf(":%d", core.Config.App.Port), fiber.ListenConfig{
		DisableStartupMessage: true,
	})
}

func lifespan() {
	core.LoadConfig()
	core.LoadRouter()

	util.LoadLogger()
}

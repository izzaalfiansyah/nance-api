package core

import (
	"nance/docs"
	"nance/module/health"

	"github.com/gofiber/fiber/v3"
	"github.com/yokeTH/gofiber-scalar/scalar/v3"
)

var Router *fiber.App

func LoadRouter() {
	Router = fiber.New()

	health.Register(Router)

	Router.Get("/docs/*", scalar.New(scalar.Config{
		FileContentString: docs.SwaggerInfo.ReadDoc(),
	}))
}

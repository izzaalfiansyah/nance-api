package core

import (
	_ "nance/docs"

	"github.com/gofiber/fiber/v3"
	"github.com/yokeTH/gofiber-scalar/scalar/v3"
)

var Router *fiber.App

func LoadRouter() {
	Router = fiber.New()
	Router.Get("/docs", scalar.New())
}

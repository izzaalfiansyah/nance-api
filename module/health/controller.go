package health

import (
	"nance/util/api"

	"github.com/gofiber/fiber/v3"
)

type HealthController struct {
	service HealthService
}

func Register(app *fiber.App) {
	c := HealthController{
		service: HealthService{},
	}

	r := app.Group("/health")
	r.Get("/", c.checkHealth)
}

// @Tags Health
// @Summary Check Health
// @Router /health [get]
func (controller *HealthController) checkHealth(c fiber.Ctx) {
	if err := controller.service.CheckHealth(); err != nil {
		c.JSON(api.Fail(err.Error()))
	}

	c.JSON(api.Success("Application running"))
	return
}

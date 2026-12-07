package util

import (
	"fmt"

	"nance/core"
	"nance/util/logger"

	"github.com/joho/godotenv"
)

func Lifespan() {
	var err error

	err = godotenv.Load()
	if err != nil {
		fmt.Println(".env file not found")
	}

	core.LoadConfig()
	core.LoadRouter()
	logger.LoadLogger()

	logger.Log.Info(fmt.Sprintf("Application listening on http://localhost:%d", core.Config.App.Port))
}

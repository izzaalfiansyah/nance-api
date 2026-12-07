package logger

import (
	"log/slog"
	"os"

	"nance/core"
)

var Log *slog.Logger

func LoadLogger() {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: core.Config.App.LogLevel,
	})
	Log = slog.New(handler)
}

package core

import "log/slog"

type app struct {
	Name     string
	Version  string
	Port     int
	LogLevel slog.Leveler
}

type config struct {
	App *app
}

var Config *config

func LoadConfig() {
	Config = &config{
		App: &app{
			Name:     "Nance",
			Version:  "1.0.0",
			Port:     8000,
			LogLevel: slog.LevelDebug,
		},
	}
}

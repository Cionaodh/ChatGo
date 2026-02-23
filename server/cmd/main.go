package main

import (
	"ChatGo/config"
	"ChatGo/internal/app"
	"ChatGo/pkg/logger"
	"log"
)

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config initialization failed: %s", err)
	}

	appLogger, cleanup, err := logger.GetLogger(cfg.Logger)
	if err != nil {
		log.Fatalf("Logger init error: %s", err)
	}
	defer cleanup()

	app.Run(cfg, appLogger)
}

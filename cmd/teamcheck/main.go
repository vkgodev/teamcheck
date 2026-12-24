package main

import (
	"log"
	"log/slog"
	"os"

	"github.com/vkgodev/teamcheck/internal/config"
	"github.com/vkgodev/teamcheck/internal/logger"
)

func main() {
	// Config
	cfg, err := config.New()
	if err != nil {
		log.Printf("Error loading config: %v", err)
		os.Exit(1)
	}

	// Logger
	appLogger, err := logger.New(cfg.Log.Level, cfg.Log.Format)
	if err != nil {
		log.Printf("Error initializing logger: %v", err)
		os.Exit(1)
	}
	slog.SetDefault(appLogger)
}

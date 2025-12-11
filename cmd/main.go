package main

import (
	"log"
	"time"

	"github.com/FlynntDev/Parrot-Help-Desk/internal/config"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/logger"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/server"
)

func main() {
	//TODO: Init Logger
	//TODO: Init Postgres
	//TODO: Init Server

	// Base Test Server Chi
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if err := cfg.ValidateConfig(); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}

	logger.Init("" + time.Now().Format("01_02_2006") + ".log")
	server.StartServer(&cfg.Server)
}

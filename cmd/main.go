package main

import (
	"log"
	"time"

	"github.com/FlynntDev/Parrot-Help-Desk/internal/config"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/db"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/logger"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/server"
)

func main() {

	//Init Logger
	logger.Init("" + time.Now().Format("01_02_2006") + ".log")

	//TODO: Init Postgres

	// Load Config
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}
	if err := cfg.ValidateConfig(); err != nil {
		log.Fatalf("configuration validation failed: %v", err)
	}

	//Init migrations
	if err := db.RunMigrations(cfg.Postgres, "./migrations"); err != nil {
		log.Fatal(err)
	}

	// init connect Postgres
	pool, err := db.NewPostgres(cfg.Postgres)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	//Start Server
	server.StartServer(&cfg.Server)
}

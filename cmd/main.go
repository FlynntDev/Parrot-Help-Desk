package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/FlynntDev/Parrot-Help-Desk/internal/app"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/config"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	application, err := app.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	// graceful shutdown
	go func() {
		if err := application.Run(); err != nil {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")
	// ctx для graceful shutdown
	time.Sleep(1 * time.Second)
}

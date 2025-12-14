package app

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/FlynntDev/Parrot-Help-Desk/internal/config"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/db"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/user/handlers"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/user/repository"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/user/service"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/server"
	"github.com/FlynntDev/Parrot-Help-Desk/pkg/logger"
)

type App struct {
	server *http.Server
}

func New(cfg *config.Config) (*App, error) {

	// Init global logger
	logger.Init("" + time.Now().Format("01_02_2006") + ".log")

	// Init Postgres
	pool, err := db.NewPostgres(cfg.Postgres)
	if err != nil {
		logger.Error("failed to initialize postgres", err)
		return nil, fmt.Errorf("init postgres: %w", err)
	}

	// Init migraations
	if err := db.RunMigrations(cfg.Postgres, "./migrations"); err != nil {
		logger.Error("failed to run migrations", err)
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	// Init modules

	// User module
	userRepo := repository.NewUserRepository(pool)
	userService := service.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	// TODO: Добавить другие модули (ticket, auth и т.д.)

	// Создаем роутер с модулями
	router := server.NewRouter(userHandler)

	// Init server
	addr := cfg.Server.Host + ":" + strconv.Itoa(cfg.Server.Port)
	server := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	return &App{
		server: server,
	}, nil
}

func (a *App) Run() error {
	logger.Info("starting server", "addr", a.server.Addr)
	return a.server.ListenAndServe()
}

func (a *App) Stop(ctx context.Context) error {
	logger.Info("shutting down server")
	return a.server.Shutdown(ctx)
}

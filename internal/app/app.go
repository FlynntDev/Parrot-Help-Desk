package app

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/FlynntDev/Parrot-Help-Desk/internal/config"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/db"

	// auth
	authHandlers "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/auth/handler"
	authService "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/auth/service"

	// user
	userRepository "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/user/repository"

	"github.com/FlynntDev/Parrot-Help-Desk/internal/server"
	"github.com/FlynntDev/Parrot-Help-Desk/pkg/logger"
)

type App struct {
	server *server.Server
}

func New(cfg *config.Config) (*App, error) {

	// ---------- Logger ----------
	logger.Init(time.Now().Format("01_02_2006") + ".log")

	// ---------- Database ----------
	pool, err := db.NewPostgres(cfg.Postgres)
	if err != nil {
		return nil, fmt.Errorf("init postgres: %w", err)
	}

	if err := db.RunMigrations(cfg.Postgres, "./migrations"); err != nil {
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	// ---------- Repositories ----------
	userRepo := userRepository.NewUserRepository(pool)

	// ---------- Auth module ----------
	authSvc := authService.NewAuthService(
		userRepo,
		cfg.Auth.JWTSecret,
		cfg.Auth.AccessExpire,
	)

	authHandler := authHandlers.NewAuthHandler(authSvc)

	// ---------- Router ----------
	router := server.NewRouter(
		server.RouterConfig{},
		authHandler, // 👈 ЕДИНСТВЕННЫЙ публичный модуль
	)

	// ---------- HTTP Server ----------
	addr := cfg.Server.Host + ":" + strconv.Itoa(cfg.Server.Port)

	httpServer := server.New(addr, router)

	return &App{
		server: httpServer,
	}, nil
}

func (a *App) Run() error {
	logger.Info("starting server")
	return a.server.Start()
}

func (a *App) Stop(ctx context.Context) error {
	logger.Info("shutting down server")
	return a.server.Stop(ctx)
}

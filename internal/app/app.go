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
	authMiddleware "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/auth/middleware"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/auth/repository"
	authService "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/auth/service"

	// user
	userHandler "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/user/handler"
	userRepository "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/user/repository"
	userService "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/user/service"

	// static
	staticHandler "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/static"

	// ticket
	ticketHandler "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/ticket/handler"
	ticketRepository "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/ticket/repository"
	ticketService "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/ticket/service"

	"github.com/FlynntDev/Parrot-Help-Desk/internal/server"
	"github.com/FlynntDev/Parrot-Help-Desk/pkg/logger"
)

type App struct {
	server *server.Server
}

func New(cfg *config.Config) (*App, error) {
	// ---------- Logger ----------
	logger.Init(time.Now().Format("02_01_2006") + ".log")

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
	refreshRepo := repository.NewRefreshTokenRepository(pool)
	ticketRepo := ticketRepository.NewTicketRepository(pool)

	// ---------- Services ----------
	userSvc := userService.NewUserService(userRepo)
	authSvc := authService.NewAuthService(
		userRepo,
		refreshRepo,
		cfg.Auth.JWTSecret,
		cfg.Auth.AccessExpire,
		cfg.Auth.RefreshExpire,
	)
	ticketSvc := ticketService.NewTicketService(ticketRepo)

	// ---------- Handlers ----------
	authHandler := authHandlers.NewAuthHandler(authSvc)
	userHandler := userHandler.NewUserHandler(userSvc)
	ticketHandler := ticketHandler.NewTicketHandler(ticketSvc)
	static := staticHandler.New()

	// ---------- Router ----------
	router := server.NewRouter(
		server.RouterConfig{
			AuthMiddleware: authMiddleware.JWT(cfg.Auth.JWTSecret),
		},
		static,
		authHandler, // public
		userHandler, // protected
		ticketHandler,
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

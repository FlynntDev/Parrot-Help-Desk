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
	// Инициализация логгера (используем ваш существующий логгер)
	logger.Init() // Инициализируем глобальный логгер

	// Инициализация базы данных
	pool, err := db.NewPostgres(cfg.Postgres)
	if err != nil {
		logger.Error("failed to initialize postgres", err)
		return nil, fmt.Errorf("init postgres: %w", err)
	}

	// Запуск миграций
	if err := db.RunMigrations(cfg.Postgres, "./migrations"); err != nil {
		logger.Error("failed to run migrations", err)
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	// Инициализация модулей

	// User модуль
	userRepo := repository.NewUserRepository(pool)
	userService := service.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	// TODO: Добавить другие модули (ticket, auth и т.д.)

	// Создаем роутер с модулями
	router := server.NewRouter(userHandler)

	// Добавляем статические маршруты и middleware
	router.Get("/start", func(w http.ResponseWriter, r *http.Request) {
		s := fmt.Sprintf("Сервер успешно запущен, текущее время %s", time.Now().Format(time.DateTime))
		w.Write([]byte(s))
	})

	// Server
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

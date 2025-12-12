package server

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/FlynntDev/Parrot-Help-Desk/internal/config"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/logger"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func StartServer(cfg *config.ServerConfig) error {
	r := chi.NewRouter()
	r.Use(middleware.Logger) // Использование стандартного middleware логирования

	r.Get("/start", func(w http.ResponseWriter, r *http.Request) {
		s := fmt.Sprintf("Сервер успешно запущен,текущее время %s", time.Now().Format(time.DateTime))
		w.Write([]byte(s))
	})

	r.Get("/", serveLoginPage)
	r.Get("/login", serveLoginPage)

	addr := cfg.Host + ":" + strconv.Itoa(cfg.Port)
	logger.Info("Start server", "addr", addr)
	fmt.Printf("Сервер запускается на %s\n", addr)
	return http.ListenAndServe(addr, r)
}
func serveLoginPage(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./internal/static/login.html")
}

package server

import (
	"context"
	"net/http"
)

// Server — тонкая обёртка над http.Server.
// Его задача — только запуск и корректная остановка сервера.
// Никакой логики роутинга, middleware или бизнес-кода здесь нет.
type Server struct {
	httpServer *http.Server
}

// New создаёт HTTP сервер.
// addr     — адрес вида "host:port"
// handler  — готовый HTTP handler (обычно chi.Router)
func New(addr string, handler http.Handler) *Server {
	return &Server{
		httpServer: &http.Server{
			Addr:    addr,
			Handler: handler,
		},
	}
}

// Start запускает HTTP сервер.
// Блокирующий вызов — обычно вызывается в goroutine.
func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

// Stop корректно останавливает сервер.
// Используется для graceful shutdown.
func (s *Server) Stop(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

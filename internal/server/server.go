package server

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func StartServer() error {

	r := chi.NewRouter()
	r.Use(middleware.Logger) // Использование стандартного middleware логирования

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Привет, мир! Сервер chi запущен!"))
	})

	port := ":8080" // Вы можете изменить порт на любой другой, например ":8080"
	fmt.Printf("Сервер запускается на порту %s\n", port)
	http.ListenAndServe(port, r)
	return nil
}

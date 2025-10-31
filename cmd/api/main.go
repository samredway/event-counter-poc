package main

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/samredway/event-counter/internal/kfk"
)

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	// Root
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("welcome"))
	})

	writer := kfk.NewKfkWriter()
	defer writer.Close()

	// usage/{userID}
	r.Get("/usage/{userID}", func(w http.ResponseWriter, r *http.Request) {
		userID := chi.URLParam(r, "userID")
		slog.Info(fmt.Sprintf("Retreiving usage for user: %s", userID))
	})
	r.Post("/usage/{userID}", func(w http.ResponseWriter, r *http.Request) {
		userID := chi.URLParam(r, "userID")
		writer.IncrementCounter(userID, r.Context())
		slog.Info(fmt.Sprintf("+1 for user: %s", userID))
	})

	http.ListenAndServe(":3000", r)
}

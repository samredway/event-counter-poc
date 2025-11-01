package main

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/samredway/event-counter/internal/kfk"
	"github.com/samredway/event-counter/internal/store"
)

type GetUsageResponse struct {
	UserID string `json:"userId"`
	Count  int    `json:"count"`
}

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	// Root
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("welcome"))
	})

	kfkW := kfk.NewKfkWriter()
	defer kfkW.Close()

	rStore := store.NewRedisStore()
	defer rStore.Close()

	// usage/{userID}
	r.Get("/usage/{userID}", func(w http.ResponseWriter, r *http.Request) {
		userID := chi.URLParam(r, "userID")
		count, err := rStore.GetCount(r.Context(), userID)
		if err != nil {
			http.Error(w, "Error getting count", http.StatusInternalServerError)
			slog.Error("error getting count", "err", err)
			return
		}

		slog.Info("retrieved usage", "userId", userID, "count", count)

		response := GetUsageResponse{
			Count:  count,
			UserID: userID,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})

	r.Post("/usage/{userID}", func(w http.ResponseWriter, r *http.Request) {
		userID := chi.URLParam(r, "userID")
		kfkW.IncrementCount(userID, r.Context())
		slog.Info("increment", "userId", userID)
	})

	http.ListenAndServe(":3000", r)
}

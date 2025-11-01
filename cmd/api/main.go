package main

import (
	"encoding/json"
	"fmt"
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
			slog.Error(fmt.Sprintf("Error getting count %s", err))
			return
		}

		slog.Info(fmt.Sprintf("Retrieved usage for user %s: count=%d", userID, count))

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
		slog.Info(fmt.Sprintf("+1 for user: %s", userID))
	})

	http.ListenAndServe(":3000", r)
}

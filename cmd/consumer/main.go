package main

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/samredway/event-counter/internal/store"
	"github.com/segmentio/kafka-go"
)

func main() {
	brokersEnv := os.Getenv("KAFKA_BROKERS")
	if brokersEnv == "" {
		brokersEnv = "localhost:9094"
	}
	brokers := strings.Split(brokersEnv, ",")

	kClient := kafka.NewReader(kafka.ReaderConfig{
		Brokers: brokers,
		Topic:   "increments",
		GroupID: "counter-service",
	})
	defer kClient.Close()

	rStore := store.NewRedisStore()
	defer rStore.Close()

	ctx := context.Background()

	for {
		m, err := kClient.ReadMessage(ctx)
		if err != nil {
			slog.Error("error reading from kafka", "err", err, "retryInSec", 5)
			time.Sleep(5 * time.Second)
			continue
		}

		count, err := rStore.IncrementCount(ctx, string(m.Key))
		if err != nil {
			slog.Error("failed to increment count", "userId", string(m.Key), "err", err)
			slog.Warn("redis error detected; buffering in kafka")
			time.Sleep(5 * time.Second)
			continue
		}

		slog.Info("processed", "userId", string(m.Key), "value", string(m.Value), "total", count)
	}
}

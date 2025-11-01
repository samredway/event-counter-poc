package main

import (
	"context"
	"fmt"
	"log"

	"github.com/samredway/event-counter/internal/store"
	"github.com/segmentio/kafka-go"
)

func main() {
	kClient := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "increments",
		GroupID: "counter-service",
	})

	rStore := store.NewRedisStore()
	defer rStore.Close()

	ctx := context.Background()
	var count int

	for {
		m, err := kClient.ReadMessage(ctx)
		if err != nil {
			panic(fmt.Errorf("Error reading kafka %w", err))
		}

		count, err = rStore.IncrementCount(ctx, string(m.Key))
		if err != nil {
			panic(fmt.Errorf("Error getting count from Redis %w", err))
		}

		log.Printf("key=%s val=%s total=%d\n", string(m.Key), string(m.Value), count)
	}
}

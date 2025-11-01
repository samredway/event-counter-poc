package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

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

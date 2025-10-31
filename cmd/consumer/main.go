package main

import (
	"context"
	"log"

	"github.com/segmentio/kafka-go"
)

func main() {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "increments",
		GroupID: "counter-service",
	})

	var count int

	for {
		m, err := r.ReadMessage(context.Background())
		if err != nil {
			// Many “no data yet”/rebalance/timeouts show up as wrapped errors.
			// Treat as transient; don’t increment, just loop.
			log.Printf("idle/transient read error: %v", err)
			continue
		}
		// TODO: Apply increment to cache so available to api
		count += 1

		log.Printf("key=%s val=%s total=%d\n", string(m.Key), string(m.Value), count)
	}
}

package kfk

import (
	"context"
	"os"

	"github.com/segmentio/kafka-go"
)

type KfkWriter struct {
	writer *kafka.Writer
}

func NewKfkWriter() *KfkWriter {
	brokers := os.Getenv("KAFKA_BROKERS")
	if brokers == "" {
		brokers = "localhost:9094"
	}
	
	w := &kafka.Writer{
		Addr:         kafka.TCP(brokers),
		Topic:        "increments",
		BatchTimeout: 0,
	}
	return &KfkWriter{writer: w}
}

func (kw *KfkWriter) IncrementCount(userID string, ctx context.Context) error {
	return kw.writer.WriteMessages(
		ctx,
		kafka.Message{
			Key:   []byte(userID),
			Value: []byte("1"),
		},
	)
}

func (kw *KfkWriter) Close() error {
	return kw.writer.Close()
}

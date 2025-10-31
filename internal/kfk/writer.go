package kfk

import (
	"context"

	"github.com/segmentio/kafka-go"
)

type KfkWriter struct {
	writer *kafka.Writer
}

func NewKfkWriter() *KfkWriter {
	w := &kafka.Writer{
		Addr:         kafka.TCP("localhost:9092"),
		Topic:        "increments",
		BatchTimeout: 0,
	}
	return &KfkWriter{writer: w}
}

func (kw *KfkWriter) IncrementCounter(userID string, ctx context.Context) error {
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

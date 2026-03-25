package kafka

import (
	"github.com/segmentio/kafka-go"
)

func ProduceOrder(orderID string) {
	w := kafka.NewWriter(kafka.WriterConfig{
		Brokers: []string{"kafka:9092"},
		Topic:   "order_created",
	})
	w.WriteMessages(nil, kafka.Message{
		Key:   []byte(orderID),
		Value: []byte("created"),
	})
	w.Close()
}

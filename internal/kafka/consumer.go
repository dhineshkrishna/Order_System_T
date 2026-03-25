package kafka

import (
	"github.com/segmentio/kafka-go"
)

func ConsumeOrders(handler func(string)) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{"kafka:9092"},
		Topic:   "order_created",
		GroupID: "worker-group",
	})
	for {
		msg, _ := r.ReadMessage(nil)
		handler(string(msg.Key))
	}
}

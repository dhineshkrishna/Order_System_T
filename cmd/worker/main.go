package main

import (
	"log"
	"order-system/internal/kafka"
	"order-system/internal/worker"
)

func main() {
	log.Println("Worker running...")
	kafka.ConsumeOrders(worker.ProcessOrder)
}

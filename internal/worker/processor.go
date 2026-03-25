package worker

import (
    "log"
    "order-system/internal/order"
)

func ProcessOrder(orderID string) {
    log.Printf("Processing order: %s", orderID)
    order.MarkOrderCompleted(orderID) // Update MySQL
}
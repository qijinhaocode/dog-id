package main

import (
	"dog-id/logger"
	"dog-id/order-service/handlers"
	"dog-id/order-service/models"
)

func main() {
	logger.Info("[v1.1] Order Service initialized: ready to take orders!")
	
	newOrder := models.Order{
		ID:          "123",
		UserID:      "user_abc",
		TotalAmount: 99.99,
		Status:      "Pending",
	}
	
	handlers.ProcessOrder(newOrder)
}

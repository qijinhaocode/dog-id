package main

import (
	"dog-id/logger"
	"dog-id/supplier-service/handlers"
	"dog-id/supplier-service/models"
)

func main() {
	logger.Info("Supplier Service starting up...")
	supplier := models.Supplier{ID: "SUP001", Company: "Acme Corp", Rating: 5}
	handlers.RegisterSupplier(supplier)

	product := models.Product{SKU: "SKU-001", Name: "Widget", Price: 19.99, InStock: true}
	handlers.AddProduct(product)
}

package handlers

import (
	"dog-id/logger"
	"dog-id/supplier-service/models"
)

func RegisterSupplier(supplier models.Supplier) {
	logger.Info("Registering new supplier: " + supplier.Company)
}

package handlers

import (
	"dog-id/logger"
	"dog-id/supplier-service/models"
)

func AddProduct(product models.Product) {
	if product.InStock {
		logger.Info("Adding product to inventory: " + product.Name + " (" + product.SKU + ")")
	} else {
		logger.Info("Warning: Attempting to add out-of-stock product: " + product.Name)
	}
}

package shared

import (
	"github.com/COPXD/golang-postgres/internal/product/handler"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	router *gin.Engine,
	productHandler *handler.ProductHandler,
	healthHandler *HealthHandler,
) {
	// Health Check
	registerHealthRoutes(router, healthHandler)

	// API Version 1
	api := router.Group("/api/v1")
	{
		registerProductRoutes(api, productHandler)
	}
}

func registerHealthRoutes(
	router *gin.Engine,
	healthHandler *HealthHandler,
) {
	router.GET("/health", healthHandler.Check)
}

func registerProductRoutes(
	api *gin.RouterGroup,
	productHandler *handler.ProductHandler,
) {
	products := api.Group("/products")
	{
		// Create Product
		products.POST("", productHandler.Create)

		// Read Products - Offset Pagination
		products.GET("", productHandler.FindAll)

		// Read Products - Cursor Pagination
		products.GET("/cursor", productHandler.FindAllCursor)

		// Read Product By ID
		products.GET("/:id", productHandler.FindByID)

		// Update Product
		products.PUT("/:id", productHandler.Update)

		// Delete Product
		products.DELETE("/:id", productHandler.Delete)
	}
}

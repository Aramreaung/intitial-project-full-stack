package shared

import (
	"net/http"

	"github.com/COPXD/product-service/internal/product/handler"
	"github.com/COPXD/product-service/internal/shared/apierror"
	"github.com/COPXD/product-service/internal/shared/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	router *gin.Engine,
	productHandler *handler.ProductHandler,
	healthHandler *HealthHandler,
) {
	// Health Check (No Request Body Limit)
	registerHealthRoutes(router, healthHandler)

	// API Version 1
	api := router.Group("/api/v1")

	// Apply Request Size Limit to API
	api.Use(middleware.RequestSizeLimit(
		middleware.MaxRequestBodySize,
	))

	{
		registerProductRoutes(api, productHandler)
	}

	router.NoRoute(func(c *gin.Context) {
		apierror.Write(c, http.StatusNotFound, "NOT_FOUND", "Route not found")
	})
}

func registerHealthRoutes(
	router *gin.Engine,
	healthHandler *HealthHandler,
) {
	router.GET("/health", healthHandler.Check)

	// Kubernetes Liveness Probe
	router.GET("/health/live", healthHandler.Live)

	// Kubernetes Readiness Probe
	router.GET("/health/ready", healthHandler.Ready)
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

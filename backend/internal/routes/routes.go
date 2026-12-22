package routes

import (
	"github.com/COPXD/golang-postgres/internal/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	router *gin.Engine,
	productHandler *handlers.ProductHandler,
	healthHandler *handlers.HealthHandler,
) {
	router.GET("/health", healthHandler.Check)

	api := router.Group("/api/v1")
	{
		products := api.Group("/products")
		{
			products.POST("", productHandler.Create)

			// Offset Pagination (existing)
			products.GET("", productHandler.FindAll)

			// Keyset Pagination (new)
			products.GET("/cursor", productHandler.FindAllCursor)

			products.GET("/:id", productHandler.FindByID)
			products.PUT("/:id", productHandler.Update)
			products.DELETE("/:id", productHandler.Delete)
		}
	}
}

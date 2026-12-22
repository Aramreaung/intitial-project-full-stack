package routes

import (
	"testing"

	"github.com/COPXD/golang-postgres/internal/handlers"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestSetupRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	SetupRoutes(
		router,
		handlers.NewProductHandler(nil),
		handlers.NewHealthHandler(nil),
	)

	var routes []string
	for _, route := range router.Routes() {
		routes = append(routes, route.Method+" "+route.Path)
	}

	assert.ElementsMatch(t, []string{
		"GET /health",
		"POST /api/v1/products",
		"GET /api/v1/products",
		"GET /api/v1/products/cursor",
		"GET /api/v1/products/:id",
		"PUT /api/v1/products/:id",
		"DELETE /api/v1/products/:id",
	}, routes)
}

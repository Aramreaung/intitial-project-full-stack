package shared

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/COPXD/product-service/internal/product/handler"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestSetupRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	SetupRoutes(
		router,
		handler.NewProductHandler(nil),
		NewHealthHandler(nil),
	)

	var routes []string
	for _, route := range router.Routes() {
		routes = append(routes, route.Method+" "+route.Path)
	}

	assert.ElementsMatch(t, []string{
		"GET /health",
		"GET /health/live",
		"GET /health/ready",
		"POST /api/v1/products",
		"GET /api/v1/products",
		"GET /api/v1/products/cursor",
		"GET /api/v1/products/:id",
		"PUT /api/v1/products/:id",
		"DELETE /api/v1/products/:id",
	}, routes)
}

func TestSetupRoutesUnknownPathUsesJSONError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	SetupRoutes(router, handler.NewProductHandler(nil), NewHealthHandler(nil))

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	router.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusNotFound, recorder.Code)
	assert.JSONEq(t, `{"error":"Route not found","code":"NOT_FOUND"}`, recorder.Body.String())
}

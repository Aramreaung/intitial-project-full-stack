package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestSecurityHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()

	router.Use(SecurityHeaders())

	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	request := httptest.NewRequest(
		http.MethodGet,
		"/test",
		nil,
	)

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusOK, recorder.Code)

	headers := recorder.Header()

	assert.Equal(
		t,
		"nosniff",
		headers.Get("X-Content-Type-Options"),
	)

	assert.Equal(
		t,
		"DENY",
		headers.Get("X-Frame-Options"),
	)

	assert.Equal(
		t,
		"0",
		headers.Get("X-XSS-Protection"),
	)

	assert.Equal(
		t,
		"strict-origin-when-cross-origin",
		headers.Get("Referrer-Policy"),
	)

	assert.Equal(
		t,
		"camera=(), microphone=(), geolocation=()",
		headers.Get("Permissions-Policy"),
	)

	assert.Equal(
		t,
		"no-store",
		headers.Get("Cache-Control"),
	)
}

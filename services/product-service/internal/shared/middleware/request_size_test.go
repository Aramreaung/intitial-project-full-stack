package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequestSizeLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		body           string
		contentLength  int64
		maxBytes       int64
		expectedStatus int
	}{
		{
			name:           "request smaller than limit",
			body:           "hello",
			contentLength:  5,
			maxBytes:       10,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "request equal to limit",
			body:           "1234567890",
			contentLength:  10,
			maxBytes:       10,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "request larger than limit",
			body:           "12345678901",
			contentLength:  11,
			maxBytes:       10,
			expectedStatus: http.StatusRequestEntityTooLarge,
		},
		{
			name:           "chunked request larger than limit",
			body:           "12345678901",
			contentLength:  -1,
			maxBytes:       10,
			expectedStatus: http.StatusRequestEntityTooLarge,
		},
		{
			name:           "invalid zero limit",
			body:           "hello",
			contentLength:  5,
			maxBytes:       0,
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()

			router.POST(
				"/test",
				RequestSizeLimit(tt.maxBytes),
				func(c *gin.Context) {
					body, err := http.MaxBytesReader(
						c.Writer,
						c.Request.Body,
						tt.maxBytes,
					).Read(make([]byte, len(tt.body)+1))

					if err != nil {
						if err.Error() == "http: request body too large" {
							c.Status(http.StatusRequestEntityTooLarge)
							return
						}
						c.Status(http.StatusInternalServerError)
						return
					}

					_ = body
					c.Status(http.StatusOK)
				},
			)

			request := httptest.NewRequest(
				http.MethodPost,
				"/test",
				strings.NewReader(tt.body),
			)
			request.ContentLength = tt.contentLength

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)

			assert.Equal(t, tt.expectedStatus, recorder.Code)
		})
	}
}

func TestRequestSizeLimitRejectsInvalidConfiguration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.POST("/test", RequestSizeLimit(-1))

	request := httptest.NewRequest(
		http.MethodPost,
		"/test",
		strings.NewReader("hello"),
	)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusInternalServerError, recorder.Code)
}

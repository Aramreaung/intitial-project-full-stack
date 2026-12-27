package middleware

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"syscall"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

var recoveryLogCaptureMu sync.Mutex

func captureRecoveryLog(t *testing.T) *bytes.Buffer {
	t.Helper()

	recoveryLogCaptureMu.Lock()
	previousWriter := log.Writer()
	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() {
		log.SetOutput(previousWriter)
		recoveryLogCaptureMu.Unlock()
	})

	return &logs
}

func TestRecoveryReturnsSafeJSONBeforeResponseIsWritten(t *testing.T) {
	gin.SetMode(gin.TestMode)

	logs := captureRecoveryLog(t)

	router := gin.New()
	router.Use(Recovery())
	router.GET("/panic", func(*gin.Context) {
		panic("secret panic value")
	})

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/panic", nil))

	assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	assert.JSONEq(t, `{"error":"An unexpected error occurred","code":"INTERNAL_SERVER_ERROR"}`, recorder.Body.String())
	assert.Contains(t, logs.String(), "panic recovered type=string")
	assert.Equal(t, 1, strings.Count(logs.String(), "panic recovered"))
	assert.NotContains(t, logs.String(), "[Recovery]")
	assert.NotContains(t, logs.String(), "secret panic value")
}

func TestRecoveryDoesNotWriteSecondResponseAfterCommit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	logs := captureRecoveryLog(t)

	router := gin.New()
	router.Use(Recovery())
	router.GET("/partial", func(c *gin.Context) {
		c.Writer.WriteHeader(http.StatusAccepted)
		_, _ = c.Writer.Write([]byte("partial response"))
		panic("secret panic value")
	})

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/partial", nil))

	assert.Equal(t, http.StatusAccepted, recorder.Code)
	assert.Equal(t, "partial response", recorder.Body.String())
	assert.NotContains(t, recorder.Body.String(), `"error"`)
	assert.NotContains(t, logs.String(), "secret panic value")
}

func TestRecoveryDoesNotWriteOrLogAfterBrokenConnectionPanic(t *testing.T) {
	gin.SetMode(gin.TestMode)

	for _, test := range []struct {
		name       string
		panicValue error
	}{
		{name: "broken pipe", panicValue: fmt.Errorf("secret panic value: %w", syscall.EPIPE)},
		{name: "connection reset", panicValue: fmt.Errorf("secret panic value: %w", syscall.ECONNRESET)},
		{name: "abort handler", panicValue: http.ErrAbortHandler},
	} {
		t.Run(test.name, func(t *testing.T) {
			logs := captureRecoveryLog(t)

			router := gin.New()
			router.Use(Recovery())
			router.GET("/abort", func(*gin.Context) {
				panic(test.panicValue)
			})

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/abort", nil))

			assert.Empty(t, strings.TrimSpace(recorder.Body.String()))
			assert.NotContains(t, recorder.Body.String(), `"error"`)
			assert.Empty(t, logs.String())
			assert.NotContains(t, logs.String(), "secret panic value")
		})
	}
}

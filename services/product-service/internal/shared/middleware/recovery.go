package middleware

import (
	"errors"
	"log"
	"net/http"
	"runtime/debug"
	"syscall"

	"github.com/COPXD/product-service/internal/shared/apierror"
	"github.com/gin-gonic/gin"
)

func Recovery() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered any) {
		if err, ok := recovered.(error); ok && isBrokenConnection(err) {
			_ = c.Error(err)
			c.Abort()
			return
		}

		log.Printf("panic recovered type=%T\n%s", recovered, debug.Stack())

		if c.Writer.Written() {
			c.Abort()
			return
		}

		apierror.Write(
			c,
			http.StatusInternalServerError,
			"INTERNAL_SERVER_ERROR",
			"An unexpected error occurred",
		)
		c.Abort()
	})
}

func isBrokenConnection(err error) bool {
	return errors.Is(err, syscall.EPIPE) ||
		errors.Is(err, syscall.ECONNRESET) ||
		errors.Is(err, http.ErrAbortHandler)
}

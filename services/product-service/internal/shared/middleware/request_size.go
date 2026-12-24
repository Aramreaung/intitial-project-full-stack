package middleware

import (
	"bytes"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

const MaxRequestBodySize int64 = 1 << 20 // 1 MiB

func RequestSizeLimit(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if maxBytes <= 0 {
			c.AbortWithStatusJSON(
				http.StatusInternalServerError,
				gin.H{"error": "invalid request size configuration"},
			)
			return
		}

		if c.Request.ContentLength > maxBytes {
			c.AbortWithStatusJSON(
				http.StatusRequestEntityTooLarge,
				gin.H{"error": "request body too large"},
			)
			return
		}

		body, err := io.ReadAll(
			io.LimitReader(c.Request.Body, maxBytes+1),
		)
		if err != nil {
			c.AbortWithStatusJSON(
				http.StatusBadRequest,
				gin.H{"error": "failed to read request body"},
			)
			return
		}

		if int64(len(body)) > maxBytes {
			c.AbortWithStatusJSON(
				http.StatusRequestEntityTooLarge,
				gin.H{"error": "request body too large"},
			)
			return
		}

		c.Request.Body = io.NopCloser(bytes.NewReader(body))
		c.Request.ContentLength = int64(len(body))

		c.Next()
	}
}

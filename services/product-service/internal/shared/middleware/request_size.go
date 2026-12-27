package middleware

import (
	"bytes"
	"errors"
	"io"
	"net/http"

	"github.com/COPXD/product-service/internal/shared/apierror"
	"github.com/gin-gonic/gin"
)

const MaxRequestBodySize int64 = 1 << 20 // 1 MiB

func RequestSizeLimit(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if maxBytes <= 0 {
			apierror.Internal(c, "request_size.configuration", errors.New("invalid request size configuration"))
			c.Abort()
			return
		}

		if c.Request.ContentLength > maxBytes {
			apierror.Write(c, http.StatusRequestEntityTooLarge, "REQUEST_TOO_LARGE", "Request body too large")
			c.Abort()
			return
		}

		body, err := io.ReadAll(
			io.LimitReader(c.Request.Body, maxBytes+1),
		)
		if err != nil {
			apierror.Write(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
			c.Abort()
			return
		}

		if int64(len(body)) > maxBytes {
			apierror.Write(c, http.StatusRequestEntityTooLarge, "REQUEST_TOO_LARGE", "Request body too large")
			c.Abort()
			return
		}

		c.Request.Body = io.NopCloser(bytes.NewReader(body))
		c.Request.ContentLength = int64(len(body))

		c.Next()
	}
}

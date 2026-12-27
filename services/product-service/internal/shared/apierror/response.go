package apierror

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response preserves the existing string error field and adds a stable code.
type Response struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

func Write(c *gin.Context, status int, code, message string) {
	c.JSON(status, Response{
		Error: message,
		Code:  code,
	})
}

func Internal(c *gin.Context, operation string, err error) {
	log.Printf("operation=%s internal_error=%v", operation, err)
	Write(
		c,
		http.StatusInternalServerError,
		"INTERNAL_SERVER_ERROR",
		"An unexpected error occurred",
	)
}

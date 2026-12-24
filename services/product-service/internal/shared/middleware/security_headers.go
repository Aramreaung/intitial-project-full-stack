package middleware

import "github.com/gin-gonic/gin"

func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		headers := c.Writer.Header()

		// Prevent MIME type sniffing
		headers.Set("X-Content-Type-Options", "nosniff")

		// Prevent clickjacking
		headers.Set("X-Frame-Options", "DENY")

		// Enable browser XSS protection compatibility
		headers.Set("X-XSS-Protection", "0")

		// Control referrer information
		headers.Set("Referrer-Policy", "strict-origin-when-cross-origin")

		// Restrict browser features
		headers.Set(
			"Permissions-Policy",
			"camera=(), microphone=(), geolocation=()",
		)

		// Prevent browsers from caching sensitive API responses
		headers.Set("Cache-Control", "no-store")

		c.Next()
	}
}

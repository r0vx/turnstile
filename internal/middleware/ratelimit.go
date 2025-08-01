package middleware

import (
	"net/http"

	"github.com/r0vx/turnstile/internal/config"
	"github.com/r0vx/turnstile/internal/models"

	"github.com/gin-gonic/gin"
)

// RateLimitMiddleware checks browser limit
func RateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		cfg := config.GetConfig()

		// Check if browser limit is reached
		if cfg.IsBrowserLimitReached() {
			c.JSON(http.StatusTooManyRequests, models.ErrTooManyReqs)
			c.Abort()
			return
		}

		c.Next()
	}
}

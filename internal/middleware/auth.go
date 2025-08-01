package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"github.com/r0vx/turnstile/internal/config"
	"github.com/r0vx/turnstile/internal/models"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware validates the auth token if configured
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		cfg := config.GetConfig()

		// Skip auth if no token is configured
		if cfg.AuthToken == "" {
			c.Next()
			return
		}

		// Read the request body
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse(http.StatusBadRequest, "Failed to read request body"))
			c.Abort()
			return
		}

		// Restore the request body for later use
		c.Request.Body = io.NopCloser(bytes.NewBuffer(body))

		// Parse the request
		var req models.ScraperRequest
		if err := json.Unmarshal(body, &req); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse(http.StatusBadRequest, "Invalid JSON"))
			c.Abort()
			return
		}

		// Check auth token
		if req.AuthToken != cfg.AuthToken {
			c.JSON(http.StatusUnauthorized, models.ErrUnauthorized)
			c.Abort()
			return
		}

		// Store the request in context for later use
		c.Set("request", req)
		c.Next()
	}
}

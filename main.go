package main

import (
	browsermanager "cf-clearance-scraper-go/internal/browser"
	"cf-clearance-scraper-go/internal/config"
	"cf-clearance-scraper-go/internal/handlers"
	"cf-clearance-scraper-go/internal/middleware"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.GetConfig()

	// Set gin mode based on environment
	if cfg.Environment != "development" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize global browser manager (like Node.js version)
	log.Println("🚀 Initializing global browser manager...")
	browserManager := browsermanager.GetGlobalManager()
	
	// Setup graceful shutdown with browser cleanup
	setupGracefulShutdown(browserManager)

	// Create gin router
	router := gin.Default()

	// Add CORS middleware
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusOK)
			return
		}

		c.Next()
	})

	// Create handlers
	scraperHandler := handlers.NewScraperHandler()

	// Setup routes with middleware
	router.POST("/cf-clearance-scraper",
		middleware.RateLimitMiddleware(),
		middleware.AuthMiddleware(),
		scraperHandler.HandleScraper,
	)

	// Start server
	port := ":" + cfg.Port
	log.Printf("Server starting on port %s", cfg.Port)

	server := &http.Server{
		Addr:         port,
		Handler:      router,
		ReadTimeout:  cfg.Timeout,
		WriteTimeout: cfg.Timeout,
	}

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func setupGracefulShutdown(browserManager *browsermanager.GlobalBrowserManager) {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-c
		log.Println("Shutting down gracefully...")
		log.Println("🧹 Closing global browser manager...")
		if err := browserManager.Close(); err != nil {
			log.Printf("Error closing browser manager: %v", err)
		}
		time.Sleep(1 * time.Second)
		os.Exit(0)
	}()
}

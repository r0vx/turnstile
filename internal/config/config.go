package config

import (
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/joho/godotenv"
)

// Config holds the application configuration
type Config struct {
	Port          string
	AuthToken     string
	BrowserLimit  int
	Timeout       time.Duration
	SkipLaunch    bool
	Environment   string
	BrowserLength int
	mu            sync.RWMutex
}

var (
	instance *Config
	once     sync.Once
)

// GetConfig returns the singleton config instance
func GetConfig() *Config {
	once.Do(func() {
		instance = loadConfig()
	})
	return instance
}

// loadConfig loads configuration from environment variables
func loadConfig() *Config {
	// Load .env file if it exists
	_ = godotenv.Load()

	config := &Config{
		Port:          getEnv("PORT", "3000"),
		AuthToken:     getEnv("authToken", ""),
		BrowserLimit:  getEnvInt("browserLimit", 20),
		Timeout:       time.Duration(getEnvInt("timeOut", 60000)) * time.Millisecond,
		SkipLaunch:    getEnv("SKIP_LAUNCH", "false") == "true",
		Environment:   getEnv("NODE_ENV", "production"),
		BrowserLength: 0,
	}

	return config
}

// getEnv gets environment variable with default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt gets environment variable as integer with default value
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// IncrementBrowserLength increments the browser counter
func (c *Config) IncrementBrowserLength() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.BrowserLength++
}

// DecrementBrowserLength decrements the browser counter
func (c *Config) DecrementBrowserLength() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.BrowserLength > 0 {
		c.BrowserLength--
	}
}

// GetBrowserLength returns the current browser counter
func (c *Config) GetBrowserLength() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.BrowserLength
}

// IsBrowserLimitReached checks if browser limit is reached
func (c *Config) IsBrowserLimitReached() bool {
	return c.GetBrowserLength() >= c.BrowserLimit
}

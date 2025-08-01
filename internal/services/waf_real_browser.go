package services

import (
	"fmt"
	"log"
	"time"

	browsermanager "github.com/r0vx/turnstile/internal/browser"
	"github.com/r0vx/turnstile/internal/models"

	"github.com/HNRow/puppeteer-real-browser-go/pkg/browser"
)

// WAFRealBrowserService handles WAF session extraction using puppeteer-real-browser-go
type WAFRealBrowserService struct{}

// WAFSession represents the extracted session data
type WAFSession struct {
	Cookies []models.Cookie   `json:"cookies"`
	Headers map[string]string `json:"headers"`
}

// NewWAFRealBrowserService creates a new WAF service using real browser
func NewWAFRealBrowserService() *WAFRealBrowserService {
	return &WAFRealBrowserService{}
}

// GetSession extracts WAF session information using global browser
func (s *WAFRealBrowserService) GetSession(req *models.ScraperRequest) (*WAFSession, error) {
	if req.URL == "" {
		return nil, models.ErrMissingURL
	}

	// Get global browser manager (like Node.js version)
	browserManager := browsermanager.GetGlobalManager()

	// Get context from pool (like Node.js contextPool.getContext())
	log.Printf("🚀 Getting browser context from pool for WAF session extraction...")
	instance, err := browserManager.GetContext()
	if err != nil {
		return nil, fmt.Errorf("failed to get browser context from pool: %w", err)
	}

	// Ensure context is released back to pool
	defer func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("🚨 PANIC during context release: %v", r)
			}
		}()

		log.Printf("🧹 Releasing context back to pool...")
		if releaseErr := browserManager.ReleaseContext(instance); releaseErr != nil {
			log.Printf("❌ Error releasing context (non-fatal): %v", releaseErr)
		}
		log.Printf("🔄 Context release completed, program continues...")
	}()

	page := instance.Page()

	// Get Accept-Language header first
	acceptLanguage := s.getAcceptLanguage()

	// Navigate to URL
	log.Printf("🌐 Navigating to URL: %s", req.URL)
	err = page.Navigate(req.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to navigate: %w", err)
	}
	log.Printf("✅ Successfully navigated to %s", req.URL)

	// Wait for page load and any redirects
	time.Sleep(3 * time.Second)

	// Extract headers
	headers := s.buildHeaders(acceptLanguage)

	// Extract cookies
	log.Println("🍪 Extracting cookies...")
	cookies, err := s.extractCookies(page, req.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to extract cookies: %w", err)
	}

	session := &WAFSession{
		Cookies: cookies,
		Headers: headers,
	}

	log.Printf("🎉 Successfully extracted WAF session (cookies: %d, headers: %d)", len(cookies), len(headers))
	return session, nil
}

// getAcceptLanguage generates a realistic Accept-Language header
func (s *WAFRealBrowserService) getAcceptLanguage() string {
	// Return a common Accept-Language header
	return "en-US,en;q=0.9,zh-CN;q=0.8,zh;q=0.7"
}

// buildHeaders creates common HTTP headers
func (s *WAFRealBrowserService) buildHeaders(acceptLanguage string) map[string]string {
	headers := map[string]string{
		"User-Agent":                "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		"Accept":                    "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7",
		"Accept-Language":           acceptLanguage,
		"Accept-Encoding":           "gzip, deflate, br",
		"DNT":                       "1",
		"Connection":                "keep-alive",
		"Upgrade-Insecure-Requests": "1",
		"Sec-Fetch-Dest":            "document",
		"Sec-Fetch-Mode":            "navigate",
		"Sec-Fetch-Site":            "none",
		"Sec-Fetch-User":            "?1",
		"Cache-Control":             "max-age=0",
	}

	return headers
}

// extractCookies extracts cookies from the page
func (s *WAFRealBrowserService) extractCookies(page browser.Page, url string) ([]models.Cookie, error) {
	// Use JavaScript to extract cookies
	result, err := page.Evaluate(`
		(() => {
			const cookies = [];
			document.cookie.split(';').forEach(cookie => {
				const parts = cookie.trim().split('=');
				if (parts.length === 2) {
					cookies.push({
						name: parts[0],
						value: parts[1],
						domain: window.location.hostname,
						path: '/',
						expires: 0,
						httpOnly: false,
						secure: window.location.protocol === 'https:',
						sameSite: 'Lax'
					});
				}
			});
			return cookies;
		})()
	`)

	if err != nil {
		return nil, fmt.Errorf("failed to extract cookies: %w", err)
	}

	var cookies []models.Cookie

	// Parse the result
	if cookieArray, ok := result.([]interface{}); ok {
		for _, cookieData := range cookieArray {
			if cookieMap, ok := cookieData.(map[string]interface{}); ok {
				cookie := models.Cookie{
					Name:     getString(cookieMap, "name"),
					Value:    getString(cookieMap, "value"),
					Domain:   getString(cookieMap, "domain"),
					Path:     getString(cookieMap, "path"),
					Expires:  getInt64(cookieMap, "expires"),
					HTTPOnly: getBool(cookieMap, "httpOnly"),
					Secure:   getBool(cookieMap, "secure"),
					SameSite: getString(cookieMap, "sameSite"),
				}
				cookies = append(cookies, cookie)
			}
		}
	}

	return cookies, nil
}

// Helper functions to safely extract values from map
func getString(m map[string]interface{}, key string) string {
	if val, ok := m[key].(string); ok {
		return val
	}
	return ""
}

func getInt64(m map[string]interface{}, key string) int64 {
	if val, ok := m[key].(float64); ok {
		return int64(val)
	}
	return 0
}

func getBool(m map[string]interface{}, key string) bool {
	if val, ok := m[key].(bool); ok {
		return val
	}
	return false
}

// Close closes the service (no-op for this implementation)
func (s *WAFRealBrowserService) Close() error {
	return nil
}

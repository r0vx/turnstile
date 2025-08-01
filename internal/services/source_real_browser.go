package services

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/r0vx/turnstile/internal/models"

	browsermanager "github.com/r0vx/turnstile/internal/browser"

	"github.com/HNRow/puppeteer-real-browser-go/pkg/browser"
)

// SourceRealBrowserService handles source extraction using puppeteer-real-browser-go
type SourceRealBrowserService struct{}

// NewSourceRealBrowserService creates a new source service using real browser
func NewSourceRealBrowserService() *SourceRealBrowserService {
	return &SourceRealBrowserService{}
}

// GetSource extracts page source bypassing Cloudflare protection using global browser
func (s *SourceRealBrowserService) GetSource(req *models.ScraperRequest) (string, error) {
	if req.URL == "" {
		return "", models.ErrMissingURL
	}

	// Get global browser manager (like Node.js version)
	browserManager := browsermanager.GetGlobalManager()

	// Get context from pool (like Node.js contextPool.getContext())
	log.Printf("🚀 Getting browser context from pool for source extraction...")
	instance, err := browserManager.GetContext()
	if err != nil {
		return "", fmt.Errorf("failed to get browser context from pool: %w", err)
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

	// Navigate to URL
	log.Printf("🌐 Navigating to URL: %s", req.URL)
	err = page.Navigate(req.URL)
	if err != nil {
		return "", fmt.Errorf("failed to navigate: %w", err)
	}
	log.Printf("✅ Successfully navigated to %s", req.URL)

	// Wait for page load and check for redirects
	time.Sleep(3 * time.Second)

	// Check current URL
	currentURL, err := page.GetURL()
	if err != nil {
		return "", fmt.Errorf("failed to get current URL: %w", err)
	}

	// Check if we got redirected
	targetURLs := []string{req.URL, req.URL + "/"}
	isTargetURL := false
	for _, targetURL := range targetURLs {
		if strings.EqualFold(currentURL, targetURL) {
			isTargetURL = true
			break
		}
	}

	if !isTargetURL {
		log.Printf("⚠️ Redirected to different URL: %s", currentURL)
	}

	// Wait for any dynamic content to load
	log.Println("⏳ Waiting for dynamic content...")
	time.Sleep(2 * time.Second)

	// Get page HTML
	log.Println("📄 Extracting page source...")
	html, err := s.getPageHTML(page)
	if err != nil {
		return "", fmt.Errorf("failed to get page HTML: %w", err)
	}

	if len(html) == 0 {
		return "", fmt.Errorf("empty page content")
	}

	log.Printf("🎉 Successfully extracted source (length: %d)", len(html))
	return html, nil
}

// getPageHTML extracts the HTML content from the page
func (s *SourceRealBrowserService) getPageHTML(page browser.Page) (string, error) {
	// Use JavaScript to get the HTML content
	result, err := page.Evaluate(`document.documentElement.outerHTML`)
	if err != nil {
		return "", fmt.Errorf("failed to evaluate HTML extraction: %w", err)
	}

	if html, ok := result.(string); ok {
		return html, nil
	}

	return "", fmt.Errorf("failed to convert result to string")
}

// Close closes the service (no-op for this implementation)
func (s *SourceRealBrowserService) Close() error {
	return nil
}

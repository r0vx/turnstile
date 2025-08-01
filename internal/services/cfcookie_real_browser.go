package services

import (
	"fmt"
	"log"
	"time"

	"github.com/r0vx/turnstile/internal/models"

	browsermanager "github.com/r0vx/turnstile/internal/browser"

	"github.com/HNRow/puppeteer-real-browser-go/pkg/browser"
)

// CFCookieRealBrowserService handles cf_clearance cookie extraction using puppeteer-real-browser-go
type CFCookieRealBrowserService struct{}

// NewCFCookieRealBrowserService creates a new CF cookie service using real browser
func NewCFCookieRealBrowserService() *CFCookieRealBrowserService {
	return &CFCookieRealBrowserService{}
}

// GetCFClearance extracts cf_clearance cookie value using global browser
func (s *CFCookieRealBrowserService) GetCFClearance(req *models.ScraperRequest) (string, error) {
	if req.URL == "" {
		return "", models.ErrMissingURL
	}

	// Get global browser manager (like Node.js version)
	browserManager := browsermanager.GetGlobalManager()

	// Get context from pool (like Node.js contextPool.getContext())
	log.Printf("🚀 Getting browser context from pool for cf_clearance extraction...")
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
	log.Printf("🌐 正在访问: %s", req.URL)
	err = page.Navigate(req.URL)
	if err != nil {
		return "", fmt.Errorf("failed to navigate: %w", err)
	}
	log.Println("等待页面加载和 Cloudflare 验证...")

	// Wait for initial page load
	time.Sleep(3 * time.Second)

	maxWaitTime := 90 * time.Second
	checkInterval := 3 * time.Second
	startTime := time.Now()

	for time.Since(startTime) < maxWaitTime {
		// Check for cf_clearance cookie
		cfClearance, found := s.checkForCFClearanceCookie(page)
		if found && cfClearance != "" {
			log.Println("✅ 成功获取 cf_clearance cookie")
			return cfClearance, nil
		}

		// Check page status
		isCloudflareChallenge, err := s.isCloudflareChallengePage(page)
		if err != nil {
			log.Printf("检查页面状态时发生错误: %v", err)
		} else if isCloudflareChallenge {
			elapsed := time.Since(startTime).Seconds()
			log.Printf("⏳ Cloudflare 验证中... (%.0f/%.0fs)", elapsed, maxWaitTime.Seconds())
		} else {
			elapsed := time.Since(startTime).Seconds()
			log.Printf("🔍 页面已加载，等待 cf_clearance cookie... (%.0f/%.0fs)", elapsed, maxWaitTime.Seconds())

			// If page is loaded but no challenge page, try refreshing occasionally
			if elapsed > 15 && int(elapsed)%30 == 0 {
				log.Println("🔄 尝试刷新页面以触发 Cloudflare 验证...")
				err = page.Navigate(req.URL) // Refresh by navigating again
				if err != nil {
					log.Printf("刷新页面失败: %v", err)
				} else {
					time.Sleep(2 * time.Second) // Wait for refresh
				}
			}
		}

		time.Sleep(checkInterval)
	}

	// If we reach here, cf_clearance cookie was not found
	return "", fmt.Errorf("cf_clearance cookie not found after waiting %.0f seconds", maxWaitTime.Seconds())
}

// checkForCFClearanceCookie checks if cf_clearance cookie exists
func (s *CFCookieRealBrowserService) checkForCFClearanceCookie(page browser.Page) (string, bool) {
	// Use JavaScript to check for cf_clearance cookie
	result, err := page.Evaluate(`
		(() => {
			const cookies = document.cookie.split(';');
			for (let cookie of cookies) {
				const parts = cookie.trim().split('=');
				if (parts[0] === 'cf_clearance' && parts[1]) {
					return parts[1];
				}
			}
			return null;
		})()
	`)

	if err != nil {
		log.Printf("检查cookie时发生错误: %v", err)
		return "", false
	}

	if cfClearance, ok := result.(string); ok && cfClearance != "" {
		return cfClearance, true
	}

	return "", false
}

// isCloudflareChallengePage checks if the current page is a Cloudflare challenge page
func (s *CFCookieRealBrowserService) isCloudflareChallengePage(page browser.Page) (bool, error) {
	// Use JavaScript to check page content
	result, err := page.Evaluate(`
		(() => {
			const content = document.body.innerText.toLowerCase();
			return content.includes('just a moment') ||
				   content.includes('cf-browser-verification') ||
				   content.includes('checking if the site connection is secure') ||
				   content.includes('ddos protection by cloudflare') ||
				   content.includes('ray id:') ||
				   content.includes('cloudflare');
		})()
	`)

	if err != nil {
		return false, err
	}

	if isChallenge, ok := result.(bool); ok {
		return isChallenge, nil
	}

	return false, nil
}

// Close closes the service (no-op for this implementation)
func (s *CFCookieRealBrowserService) Close() error {
	return nil
}

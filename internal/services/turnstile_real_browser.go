package services

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net/url"
	"os"
	"strings"
	"time"

	browsermanager "github.com/r0vx/turnstile/internal/browser"
	"github.com/r0vx/turnstile/internal/models"

	"github.com/HNRow/puppeteer-real-browser-go/pkg/browser"
)

// TurnstileRealBrowserService handles Turnstile solving using puppeteer-real-browser-go
type TurnstileRealBrowserService struct{}

// NewTurnstileRealBrowserService creates a new turnstile service using real browser
func NewTurnstileRealBrowserService() *TurnstileRealBrowserService {
	return &TurnstileRealBrowserService{}
}

// SolveMin solves Turnstile with minimal page load using global browser instance
func (s *TurnstileRealBrowserService) SolveMin(req *models.ScraperRequest) (string, error) {
	if req.URL == "" {
		return "", models.ErrMissingURL
	}

	// Get global browser manager (like Node.js version)
	browserManager := browsermanager.GetGlobalManager()

	// Get context from pool (like Node.js contextPool.getContext())
	log.Printf("🚀 Getting browser context from pool for Turnstile MIN mode...")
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

	// For MIN mode, use reliable request interception like Node.js version
	log.Printf("🎯 MIN mode: Setting up request interception...")

	// Get site key - CRITICAL: Don't use default, use actual site's sitekey for proper validation
	siteKey := req.SiteKey
	if siteKey == "" {
		// Try to extract sitekey from the target URL first
		log.Printf("⚠️ No siteKey provided, will attempt to extract from page")
		// For now, let's use a more generic approach - fetch the page first to get the real sitekey
		siteKey = "0x4AAAAAAADnPIDROrmt1Wwj" // Fallback only
	}

	// Create the fake page HTML content
	fakePageHTML := s.createFakePageHTML(siteKey)

	// CRITICAL: Set up request interception exactly like Node.js version
	log.Printf("🎯 Setting up request interception like Node.js...")

	// First set up the handler BEFORE enabling interception
	targetURL := req.URL
	interceptCount := 0
	var requestHandler browser.RequestHandler = func(interceptedReq *browser.InterceptedRequest) error {
		interceptCount++
		log.Printf("🌐 [%d] Intercepted request: %s (type: %s)", interceptCount, interceptedReq.URL, interceptedReq.ResourceType)

		// Exact matching logic from Node.js version
		urlsToMatch := []string{targetURL, targetURL + "/"}
		isMainDocument := false

		// Handle both cases: Node.js uses "document", CDP may use "Document"
		for _, matchURL := range urlsToMatch {
			resourceType := strings.ToLower(interceptedReq.ResourceType)
			if interceptedReq.URL == matchURL && resourceType == "document" {
				isMainDocument = true
				log.Printf("✅ [%d] MAIN DOCUMENT MATCHED! URL: %s, Type: %s", interceptCount, interceptedReq.URL, interceptedReq.ResourceType)
				break
			}
		}

		log.Printf("🔍 [%d] URL: %s, Type: %s, Match: %v", interceptCount, interceptedReq.URL, interceptedReq.ResourceType, isMainDocument)

		if isMainDocument {
			log.Printf("📄 [%d] >>> RESPONDING WITH FAKE PAGE (Domain: %s) <<<", interceptCount, targetURL)
			log.Printf("🔍 [%d] SiteKey: %s, HTML length: %d bytes", interceptCount, siteKey, len(fakePageHTML))

			// Enhanced response headers to match real responses better
			response := &browser.RequestResponse{
				Status: 200,
				Headers: map[string]string{
					"content-type":    "text/html; charset=utf-8",
					"cache-control":   "no-cache, no-store, must-revalidate",
					"pragma":          "no-cache",
					"expires":         "0",
					"x-frame-options": "SAMEORIGIN",
					"referrer-policy": "strict-origin-when-cross-origin",
				},
				Body:        fakePageHTML,
				ContentType: "text/html; charset=utf-8",
			}

			err := interceptedReq.Respond(response)
			if err != nil {
				log.Printf("❌ [%d] Failed to respond with fake page: %v", interceptCount, err)
				return interceptedReq.Continue()
			}
			log.Printf("✅ [%d] Successfully responded with fake Turnstile page", interceptCount)
			return nil
		} else {
			// Allow Turnstile-related requests to continue normally
			if strings.Contains(interceptedReq.URL, "challenges.cloudflare.com") ||
				strings.Contains(interceptedReq.URL, "cloudflare.com") {
				log.Printf("🔐 [%d] Allowing Turnstile request: %s", interceptCount, interceptedReq.URL)
			} else {
				log.Printf("➡️ [%d] Continuing request for: %s", interceptCount, interceptedReq.URL)
			}
			return interceptedReq.Continue()
		}
	}

	// Set the request handler first
	err = page.OnRequest(requestHandler)
	if err != nil {
		return "", fmt.Errorf("failed to set request handler: %w", err)
	}
	log.Printf("✅ Request handler set")

	// Then enable request interception
	err = page.SetRequestInterception(true)
	if err != nil {
		return "", fmt.Errorf("failed to enable request interception: %w", err)
	}
	log.Printf("✅ Request interception enabled")

	// Now navigate to the target URL (will be intercepted)
	log.Printf("🌐 Navigating to URL (will be intercepted): %s", req.URL)
	err = page.Navigate(req.URL)
	if err != nil {
		return "", fmt.Errorf("failed to navigate: %w", err)
	}
	log.Printf("✅ Navigation completed")

	// Wait a bit for DOM to be ready (matching Node.js domcontentloaded behavior)
	log.Println("⏳ Waiting for DOM content to load...")
	time.Sleep(2 * time.Second)

	// Wait for the cf-response element with timeout (exactly like Node.js version)
	log.Println("⏳ Waiting for cf-response element (60s timeout)...")

	// Manual polling with better control and logging
	maxWaitTime := 60 * time.Second
	checkInterval := 500 * time.Millisecond
	startTime := time.Now()

	var result interface{}

	for time.Since(startTime) < maxWaitTime {
		// Check if cf-response element exists and has a value
		result, err = page.Evaluate(`
			(() => {
				try {
					console.log("Checking for cf-response element...");
					const element = document.querySelector('[name="cf-response"]');
					if (element) {
						console.log("cf-response element found, value:", element.value);
						if (element.value && element.value.length > 0) {
							return element.value;
						}
					} else {
						console.log("cf-response element not found yet");
					}
					return null;
				} catch (e) {
					console.log("Error checking cf-response:", e);
					return null;
				}
			})()
		`)

		if err == nil && result != nil {
			if tokenValue, ok := result.(string); ok && len(tokenValue) > 0 {
				log.Printf("✅ Found cf-response element with token!")
				break
			}
		}

		// Log progress every 10 seconds
		elapsed := time.Since(startTime)
		if int(elapsed.Seconds())%10 == 0 && elapsed.Milliseconds()%500 < 100 {
			log.Printf("⏳ Still waiting for cf-response element... (%.0fs elapsed)", elapsed.Seconds())
		}

		time.Sleep(checkInterval)
	}

	if result == nil {
		return "", fmt.Errorf("timeout waiting for cf-response element after %v", maxWaitTime)
	}

	if err != nil {
		return "", fmt.Errorf("failed to evaluate token: %w", err)
	}

	if result == nil {
		return "", fmt.Errorf("token is null")
	}

	token, ok := result.(string)
	if !ok {
		log.Printf("❌ Token is not a string, type: %T, value: %v", result, result)
		return "", fmt.Errorf("token is not a string")
	}

	if len(token) == 0 {
		log.Printf("❌ Token is empty")
		return "", fmt.Errorf("token is empty")
	}

	// More lenient length check - some tokens might be shorter
	if len(token) < 5 {
		log.Printf("❌ Token too short (length: %d): %s", len(token), token)
		return "", fmt.Errorf("token too short: %d characters", len(token))
	}

	log.Printf("🎉 Successfully got Turnstile token (length: %d)", len(token))
	log.Printf("🔍 Token preview: %s...", token[:min(50, len(token))])
	return token, nil
}

// SolveMax solves Turnstile with full page load using puppeteer-real-browser-go
func (s *TurnstileRealBrowserService) SolveMax(req *models.ScraperRequest) (string, error) {
	if req.URL == "" {
		return "", models.ErrMissingURL
	}

	ctx := context.Background()

	// Configure browser options
	opts := &browser.ConnectOptions{
		Headless:     false,
		Turnstile:    true,
		UseCustomCDP: false, // Use standard chromedp with anti-detection
	}

	// Add proxy if provided
	if req.Proxy != nil {
		opts.Proxy = &browser.ProxyConfig{
			Host:     req.Proxy.Host,
			Port:     fmt.Sprintf("%d", req.Proxy.Port),
			Username: req.Proxy.Username,
			Password: req.Proxy.Password,
		}
	}

	// Connect to browser
	log.Printf("🚀 Starting browser for Turnstile MAX mode...")
	instance, err := browser.Connect(ctx, opts)
	if err != nil {
		return "", fmt.Errorf("failed to connect to browser: %w", err)
	}
	defer instance.Close()

	page := instance.Page()

	// Navigate to URL first (full page load - this is the difference from MIN mode)
	log.Printf("🌐 [MAX] Navigating to URL: %s", req.URL)
	err = page.Navigate(req.URL)
	if err != nil {
		return "", fmt.Errorf("failed to navigate: %w", err)
	}
	log.Printf("✅ [MAX] Successfully navigated to %s", req.URL)

	// Inject JavaScript to monitor Turnstile (matching Node.js version)
	_, err = page.Evaluate(`
		let token = null;
		async function waitForToken() {
			while (!token) {
				try {
					token = window.turnstile.getResponse();
				} catch (e) {}
				await new Promise((resolve) => setTimeout(resolve, 500));
			}
			var c = document.createElement("input");
			c.type = "hidden";
			c.name = "cf-response";
			c.value = token;
			document.body.appendChild(c);
		}
		waitForToken();
	`)
	if err != nil {
		return "", fmt.Errorf("failed to inject monitoring script: %w", err)
	}

	// Start auto-clicking Turnstile elements
	go s.autoClickTurnstile(page, ctx)

	// Wait for the cf-response element with timeout
	log.Println("⏳ [MAX] Waiting for cf-response element (60s timeout)...")

	maxWaitTime := 60 * time.Second
	checkInterval := 500 * time.Millisecond
	startTime := time.Now()

	for time.Since(startTime) < maxWaitTime {
		// Check if cf-response element exists and has a value
		result, err := page.Evaluate(`
			(() => {
				const element = document.querySelector('[name="cf-response"]');
				if (element && element.value && element.value.length > 10) {
					return element.value;
				}
				return null;
			})()
		`)

		if err == nil && result != nil {
			if token, ok := result.(string); ok && len(token) > 10 {
				log.Printf("🎉 [MAX] Successfully got Turnstile token (length: %d)", len(token))
				return token, nil
			}
		}

		time.Sleep(checkInterval)
	}

	return "", fmt.Errorf("timeout waiting for Turnstile token")
}

// loadFakePageHTML loads the fake page HTML from file and replaces site key
func (s *TurnstileRealBrowserService) loadFakePageHTML(siteKey string) (string, error) {
	content, err := os.ReadFile("static/fakePage.html")
	if err != nil {
		return "", fmt.Errorf("failed to read fake page: %w", err)
	}

	// Replace site key placeholder (matching Node.js version)
	html := strings.ReplaceAll(string(content), "<site-key>", siteKey)
	return html, nil
}

// createFakePageHTML creates the fake page HTML with Turnstile (fallback method)
func (s *TurnstileRealBrowserService) createFakePageHTML(siteKey string) string {
	if siteKey == "" {
		siteKey = "0x4AAAAAAADnPIDROrmt1Wwj" // Default Cloudflare demo site key
	}

	// Try to load from file first (this matches Node.js exactly)
	if html, err := s.loadFakePageHTML(siteKey); err == nil {
		return html
	}

	// If file loading fails, create minimal HTML exactly like Node.js static/fakePage.html
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">

<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title></title>
</head>

<body>
    <div class="turnstile"></div>
    <script src="https://challenges.cloudflare.com/turnstile/v0/api.js?onload=onloadTurnstileCallback" defer></script>
    <script>
        window.onloadTurnstileCallback = function () {
            turnstile.render('.turnstile', {
                sitekey: '%s',
                callback: function (token) {
                    var c = document.createElement('input');
                    c.type = 'hidden';
                    c.name = 'cf-response';
                    c.value = token;
                    document.body.appendChild(c);
                },
            });
        };
    </script>
</body>

</html>`, siteKey)
}

// encodeHTMLForDataURL properly encodes HTML for use in data URL
func (s *TurnstileRealBrowserService) encodeHTMLForDataURL(html string) string {
	return url.QueryEscape(html)
}

// autoClickTurnstile automatically detects and clicks Turnstile verification boxes
func (s *TurnstileRealBrowserService) autoClickTurnstile(page browser.Page, ctx context.Context) {
	log.Println("🤖 Starting Turnstile auto-clicker...")
	clickCount := 0
	lastClickTime := time.Time{}

	// Use a more random interval to appear more human-like
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Printf("🛑 Stopping Turnstile auto-clicker after %d attempts", clickCount)
			return
		case <-ticker.C:
			// Add random delay to avoid pattern detection
			if !lastClickTime.IsZero() && time.Since(lastClickTime) < 3*time.Second {
				continue // Skip this cycle if we clicked recently
			}

			// Check for Turnstile elements and click them
			found := s.checkAndClickTurnstile(page)
			if found {
				clickCount++
				lastClickTime = time.Now()
				log.Printf("🎯 Turnstile click attempt #%d", clickCount)

				// Add human-like pause after clicking
				time.Sleep(time.Duration(2000+clickCount*500) * time.Millisecond)

				// Stop after reasonable number of attempts
				if clickCount >= 5 {
					log.Printf("🛑 Stopping auto-clicker after %d attempts to avoid detection", clickCount)
					return
				}
			}
		}
	}
}

// createTempTurnstileFile creates a temporary HTML file with Turnstile
func (s *TurnstileRealBrowserService) createTempTurnstileFile(siteKey string) (string, string, error) {
	// Create the HTML content using the same structure as Node.js version
	html := s.createFakePageHTML(siteKey)

	// Create temporary file
	tempFile, err := os.CreateTemp("", "turnstile-*.html")
	if err != nil {
		return "", "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer tempFile.Close()

	// Write HTML content to file
	_, err = tempFile.WriteString(html)
	if err != nil {
		os.Remove(tempFile.Name())
		return "", "", fmt.Errorf("failed to write temp file: %w", err)
	}

	// Create file:// URL for the temp file
	fileURL := "file://" + tempFile.Name()

	log.Printf("📄 Created temporary Turnstile file: %s", tempFile.Name())
	log.Printf("🌐 File URL: %s", fileURL)

	return tempFile.Name(), fileURL, nil
}

// checkAndClickTurnstile checks for Turnstile elements and clicks them
func (s *TurnstileRealBrowserService) checkAndClickTurnstile(page browser.Page) bool {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("⚠️ Panic in checkAndClickTurnstile: %v", r)
		}
	}()

	// Execute the same JavaScript logic as the original Node.js version
	coordinates, err := page.Evaluate(`(function() {
		try {
			// First, try to find cf-turnstile-response elements
			var responseElements = document.querySelectorAll('[name="cf-turnstile-response"]');
			if (responseElements.length > 0) {
				var coords = [];
				for (var i = 0; i < responseElements.length; i++) {
					var element = responseElements[i];
					var parent = element.parentElement;
					if (parent) {
						var rect = parent.getBoundingClientRect();
						coords.push({
							x: rect.x + 30,
							y: rect.y + rect.height / 2,
							w: rect.width,
							h: rect.height,
							type: 'response'
						});
					}
				}
				if (coords.length > 0) return coords;
			}

			// If no cf-turnstile-response found, look for Turnstile divs by size
			var coordinates = [];
			var divs = document.querySelectorAll('div');
			for (var i = 0; i < divs.length; i++) {
				try {
					var item = divs[i];
					var itemCoordinates = item.getBoundingClientRect();
					var itemCss = window.getComputedStyle(item);
					if (itemCss.margin == "0px" && itemCss.padding == "0px" &&
						itemCoordinates.width > 290 && itemCoordinates.width <= 310 &&
						!item.querySelector('*')) {
						coordinates.push({
							x: itemCoordinates.x + 30,
							y: itemCoordinates.y + itemCoordinates.height / 2,
							w: itemCoordinates.width,
							h: itemCoordinates.height,
							type: 'size'
						});
					}
				} catch (err) {}
			}

			if (coordinates.length <= 0) {
				for (var j = 0; j < divs.length; j++) {
					try {
						var item2 = divs[j];
						var itemCoordinates2 = item2.getBoundingClientRect();
						if (itemCoordinates2.width > 290 && itemCoordinates2.width <= 310 &&
							!item2.querySelector('*')) {
							coordinates.push({
								x: itemCoordinates2.x + 30,
								y: itemCoordinates2.y + itemCoordinates2.height / 2,
								w: itemCoordinates2.width,
								h: itemCoordinates2.height,
								type: 'size-relaxed'
							});
						}
					} catch (err) {}
				}
			}

			return coordinates;
		} catch (e) {
			return [];
		}
	})()`)

	if err != nil {
		log.Printf("⚠️ Error executing JavaScript for Turnstile detection: %v", err)
		return false
	}

	// Parse and click coordinates
	if coordinates != nil {
		if coordsArray, ok := coordinates.([]interface{}); ok && len(coordsArray) > 0 {
			clickCount := 0
			for _, coord := range coordsArray {
				if coordMap, ok := coord.(map[string]interface{}); ok {
					if x, xOk := coordMap["x"].(float64); xOk {
						if y, yOk := coordMap["y"].(float64); yOk {
							clickType := coordMap["type"].(string)

							// Add randomness to click coordinates to appear more human-like
							randomX := x + (rand.Float64()-0.5)*10 // ±5 pixel randomness
							randomY := y + (rand.Float64()-0.5)*10 // ±5 pixel randomness

							log.Printf("🖱️ Clicking Turnstile (%s) at coordinates (%.1f, %.1f)", clickType, randomX, randomY)

							// Add pre-click delay
							time.Sleep(time.Duration(100+rand.Intn(200)) * time.Millisecond)

							// Use only RealClick for better human simulation
							page.RealClick(randomX, randomY)

							// Add post-click delay with randomness
							time.Sleep(time.Duration(200+rand.Intn(300)) * time.Millisecond)

							clickCount++
						}
					}
				}
			}
			if clickCount > 0 {
				log.Printf("✅ Clicked %d Turnstile elements", clickCount)
				return true
			}
		}
	}

	return false
}

// Close closes the browser service (no-op for this implementation)
func (s *TurnstileRealBrowserService) Close() error {
	return nil
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

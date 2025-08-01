package browser

import (
	"context"
	"fmt"
	"log"
	"sync"

	"github.com/HNRow/puppeteer-real-browser-go/pkg/browser"
)

// We don't need ContextWrapper anymore since we create browsers on demand

// ContextPool tracks active browser instances (simplified for on-demand creation)
type ContextPool struct {
	used  int
	mutex sync.RWMutex
}

// GlobalBrowserManager manages browser contexts from a single global browser
// This matches Node.js architecture: 1 global browser + contexts per request
type GlobalBrowserManager struct {
	globalBrowser *browser.BrowserInstance // Single global browser like Node.js
	contextPool   *ContextPool
	mutex         sync.RWMutex
	ctx           context.Context
	cancel        context.CancelFunc
}

var (
	globalManager *GlobalBrowserManager
	once          sync.Once
)

// GetGlobalManager returns the singleton browser manager with global browser
func GetGlobalManager() *GlobalBrowserManager {
	once.Do(func() {
		ctx, cancel := context.WithCancel(context.Background())
		globalManager = &GlobalBrowserManager{
			ctx:    ctx,
			cancel: cancel,
			contextPool: &ContextPool{
				used: 0,
			},
		}

		// 🎯 NEW APPROACH: Create single global browser like Node.js architecture
		log.Println("🚀 Creating single global browser (Node.js architecture)...")
		opts := &browser.ConnectOptions{
			Headless:     false,
			Turnstile:    true,
			UseCustomCDP: true,
			Args: []string{
				"--window-size=800,600",
				"--window-position=0,0",
			},
			ConnectOption: map[string]interface{}{
				"defaultViewport": map[string]interface{}{
					"width":  800,
					"height": 600,
				},
			},
			DisableXvfb: false,
		}

		globalBrowser, err := browser.Connect(context.Background(), opts)
		if err != nil {
			log.Printf("❌ Failed to create global browser: %v", err)
			log.Println("⚠️ Falling back to on-demand browser creation")
		} else {
			globalManager.globalBrowser = globalBrowser
			log.Println("✅ Global browser created successfully (Node.js pattern)")
		}
	})
	return globalManager
}

// No global browser methods needed - we create browsers on demand

// GetContext creates a browser context from the global browser (Node.js pattern)
func (m *GlobalBrowserManager) GetContext() (*browser.BrowserInstance, error) {
	// Increment active context count
	m.contextPool.mutex.Lock()
	m.contextPool.used++
	activeCount := m.contextPool.used
	m.contextPool.mutex.Unlock()

	// 🎯 NEW: Use global browser to create context (like Node.js browser.createBrowserContext())
	if m.globalBrowser != nil {
		log.Printf("🆕 Creating browser context from global browser (#%d)", activeCount)

		// Create browser context from global browser (like Node.js)
		browserContext, err := m.globalBrowser.CreateBrowserContext(&browser.BrowserContextOptions{})
		if err != nil {
			// Decrement on error
			m.contextPool.mutex.Lock()
			m.contextPool.used--
			m.contextPool.mutex.Unlock()
			return nil, fmt.Errorf("failed to create browser context from global browser: %w", err)
		}

		// Create browser instance from context (like Node.js context.newPage())
		instance, err := browserContext.CreateBrowserInstance()
		if err != nil {
			browserContext.Close()
			// Decrement on error
			m.contextPool.mutex.Lock()
			m.contextPool.used--
			m.contextPool.mutex.Unlock()
			return nil, fmt.Errorf("failed to create browser instance from context: %w", err)
		}

		log.Printf("✅ Browser context created from global browser (#%d)", activeCount)
		return instance, nil
	}

	// Fallback: Create new browser instance if global browser failed to initialize
	log.Printf("⚠️ Global browser not available, creating isolated browser instance (#%d)", activeCount)

	ctx := context.Background()
	opts := &browser.ConnectOptions{
		Headless:     false,
		Turnstile:    true,
		UseCustomCDP: false,
		ConnectOption: map[string]interface{}{
			"defaultViewport": nil,
		},
		DisableXvfb: false,
	}

	instance, err := browser.Connect(ctx, opts)
	if err != nil {
		// Decrement on error
		m.contextPool.mutex.Lock()
		m.contextPool.used--
		m.contextPool.mutex.Unlock()
		return nil, fmt.Errorf("failed to create fallback browser instance: %w", err)
	}

	log.Printf("✅ Fallback browser instance created (#%d)", activeCount)
	return instance, nil
}

// ReleaseContext closes the browser instance and updates counters
func (m *GlobalBrowserManager) ReleaseContext(instance *browser.BrowserInstance) error {
	if instance == nil {
		log.Printf("⚠️ ReleaseContext called with nil instance")
		return nil
	}

	// Decrement active browser count
	m.contextPool.mutex.Lock()
	m.contextPool.used--
	activeCount := m.contextPool.used
	m.contextPool.mutex.Unlock()

	// Close the isolated browser instance (like Node.js context.close())
	log.Printf("🗑️ Closing isolated browser instance (#%d remaining)", activeCount)

	// Use defer to ensure we always log completion
	defer func() {
		if r := recover(); r != nil {
			log.Printf("🚨 PANIC during browser instance close: %v", r)
		}
	}()

	if err := instance.Close(); err != nil {
		log.Printf("❌ Error closing browser instance (but continuing): %v", err)
		// Don't return error - continue program execution
		log.Printf("🔄 Program continues despite browser close error")
		return nil
	}

	log.Printf("✅ Isolated browser instance closed successfully (%d active remaining)", activeCount)
	return nil
}

// Close closes the browser manager and global browser
func (m *GlobalBrowserManager) Close() error {
	m.cancel()

	// Close global browser if it exists
	if m.globalBrowser != nil {
		log.Println("🗑️ Closing global browser...")
		if err := m.globalBrowser.Close(); err != nil {
			log.Printf("❌ Error closing global browser: %v", err)
		} else {
			log.Println("✅ Global browser closed successfully")
		}
	}

	// Clean up any remaining contexts (though they should be closed by requests)
	m.mutex.Lock()
	defer m.mutex.Unlock()

	log.Println("✅ Browser manager closed successfully")
	return nil
}

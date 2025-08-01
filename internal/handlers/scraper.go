package handlers

import (
	"log"
	"net/http"

	"github.com/r0vx/turnstile/internal/config"
	"github.com/r0vx/turnstile/internal/models"
	"github.com/r0vx/turnstile/internal/services"
	"github.com/r0vx/turnstile/internal/validator"

	"github.com/gin-gonic/gin"
)

// ScraperHandler handles the main scraper endpoint
type ScraperHandler struct {
	validator        *validator.Validator
	sourceService    *services.SourceRealBrowserService
	turnstileService *services.TurnstileRealBrowserService
	wafService       *services.WAFRealBrowserService
	cfcookieService  *services.CFCookieRealBrowserService
	config           *config.Config
}

// NewScraperHandler creates a new scraper handler
func NewScraperHandler() *ScraperHandler {
	return &ScraperHandler{
		validator:        validator.New(),
		sourceService:    services.NewSourceRealBrowserService(),
		turnstileService: services.NewTurnstileRealBrowserService(),
		wafService:       services.NewWAFRealBrowserService(),
		cfcookieService:  services.NewCFCookieRealBrowserService(),
		config:           config.GetConfig(),
	}
}

// HandleScraper handles the main scraper request
func (h *ScraperHandler) HandleScraper(c *gin.Context) {
	var req models.ScraperRequest

	// Try to get request from context (set by auth middleware)
	if reqFromContext, exists := c.Get("request"); exists {
		req = reqFromContext.(models.ScraperRequest)
	} else {
		// Parse request if not in context
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse(http.StatusBadRequest, "Invalid JSON"))
			return
		}
	}

	// Validate request
	if err := h.validator.ValidateRequest(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(http.StatusBadRequest, err.Error()))
		return
	}

	// Increment browser counter
	h.config.IncrementBrowserLength()
	defer h.config.DecrementBrowserLength()

	// Route to appropriate service based on mode
	switch req.Mode {
	case "source":
		h.handleSource(c, &req)
	case "turnstile-min":
		h.handleTurnstileMin(c, &req)
	case "turnstile-max":
		h.handleTurnstileMax(c, &req)
	case "waf-session":
		h.handleWAFSession(c, &req)
	case "cfcookie":
		h.handleCFCookie(c, &req)
	default:
		c.JSON(http.StatusBadRequest, models.ErrorResponse(http.StatusBadRequest, "Invalid mode"))
	}
}

func (h *ScraperHandler) handleSource(c *gin.Context, req *models.ScraperRequest) {
	source, err := h.sourceService.GetSource(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(http.StatusInternalServerError, err.Error()))
		return
	}

	response := models.SourceResponse{
		BaseResponse: models.BaseResponse{Code: http.StatusOK},
		Source:       source,
	}
	c.JSON(http.StatusOK, response)
}

func (h *ScraperHandler) handleTurnstileMin(c *gin.Context, req *models.ScraperRequest) {
	log.Printf("🎯 Starting Turnstile MIN mode for URL: %s, SiteKey: %s", req.URL, req.SiteKey)

	token, err := h.turnstileService.SolveMin(req)
	if err != nil {
		log.Printf("❌ Turnstile MIN failed: %v", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(http.StatusInternalServerError, err.Error()))
		return
	}

	log.Printf("🎉 Turnstile MIN succeeded, token length: %d", len(token))
	response := models.TurnstileResponse{
		BaseResponse: models.BaseResponse{Code: http.StatusOK},
		Token:        token,
	}

	log.Printf("📤 Sending response: %+v", response)
	c.JSON(http.StatusOK, response)
	log.Printf("✅ Response sent successfully")
}

func (h *ScraperHandler) handleTurnstileMax(c *gin.Context, req *models.ScraperRequest) {
	log.Printf("🎯 Starting Turnstile MAX mode for URL: %s", req.URL)
	token, err := h.turnstileService.SolveMax(req)
	if err != nil {
		log.Printf("❌ Turnstile MAX failed: %v", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(http.StatusInternalServerError, err.Error()))
		return
	}

	log.Printf("🎉 Turnstile MAX succeeded, token length: %d", len(token))
	response := models.TurnstileResponse{
		BaseResponse: models.BaseResponse{Code: http.StatusOK},
		Token:        token,
	}
	c.JSON(http.StatusOK, response)
}

func (h *ScraperHandler) handleWAFSession(c *gin.Context, req *models.ScraperRequest) {
	session, err := h.wafService.GetSession(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(http.StatusInternalServerError, err.Error()))
		return
	}

	response := models.WAFSessionResponse{
		BaseResponse: models.BaseResponse{Code: http.StatusOK},
		Cookies:      session.Cookies,
		Headers:      session.Headers,
	}
	c.JSON(http.StatusOK, response)
}

func (h *ScraperHandler) handleCFCookie(c *gin.Context, req *models.ScraperRequest) {
	cfClearance, err := h.cfcookieService.GetCFClearance(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(http.StatusInternalServerError, err.Error()))
		return
	}

	response := models.CFCookieResponse{
		BaseResponse: models.BaseResponse{Code: http.StatusOK},
		CFClearance:  cfClearance,
	}
	c.JSON(http.StatusOK, response)
}

package models

import "errors"

// Custom errors
var (
	ErrMissingURL       = errors.New("missing url parameter")
	ErrMissingSiteKey   = errors.New("missing siteKey parameter")
	ErrTimeout          = errors.New("timeout error")
	ErrBrowserContext   = errors.New("failed to create browser context")
	ErrTokenGeneration  = errors.New("failed to get token")
	ErrBrowserNotReady  = errors.New("browser is not ready")
)

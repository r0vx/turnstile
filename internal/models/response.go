package models

import "net/http"

// BaseResponse represents the basic response structure
type BaseResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message,omitempty"`
}

// SourceResponse represents response for source mode
type SourceResponse struct {
	BaseResponse
	Source string `json:"source,omitempty"`
}

// TurnstileResponse represents response for turnstile modes
type TurnstileResponse struct {
	BaseResponse
	Token string `json:"token,omitempty"`
}

// WAFSessionResponse represents response for waf-session mode
type WAFSessionResponse struct {
	BaseResponse
	Cookies []Cookie          `json:"cookies,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

// CFCookieResponse represents response for cfcookie mode
type CFCookieResponse struct {
	BaseResponse
	CFClearance string `json:"cf_clearance,omitempty"`
}

// Cookie represents a browser cookie
type Cookie struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Domain   string `json:"domain"`
	Path     string `json:"path"`
	Expires  int64  `json:"expires,omitempty"`
	HTTPOnly bool   `json:"httpOnly"`
	Secure   bool   `json:"secure"`
	SameSite string `json:"sameSite,omitempty"`
}

// ErrorResponse creates an error response
func ErrorResponse(code int, message string) BaseResponse {
	return BaseResponse{
		Code:    code,
		Message: message,
	}
}

// Common error responses
var (
	ErrBadRequest     = ErrorResponse(http.StatusBadRequest, "Bad Request")
	ErrUnauthorized   = ErrorResponse(http.StatusUnauthorized, "Unauthorized")
	ErrTooManyReqs    = ErrorResponse(http.StatusTooManyRequests, "Too Many Requests")
	ErrInternalServer = ErrorResponse(http.StatusInternalServerError, "Internal Server Error")
	ErrNotReady       = ErrorResponse(http.StatusInternalServerError, "The scanner is not ready yet. Please try again a little later.")
)

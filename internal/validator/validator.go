package validator

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/r0vx/turnstile/internal/models"

	"github.com/go-playground/validator/v10"
)

// Validator wraps the go-playground validator
type Validator struct {
	validate *validator.Validate
}

// New creates a new validator instance
func New() *Validator {
	v := validator.New()

	// Register custom validation tags
	v.RegisterValidation("url", validateURL)

	return &Validator{
		validate: v,
	}
}

// ValidateRequest validates a scraper request
func (v *Validator) ValidateRequest(req *models.ScraperRequest) error {
	// First run struct validation
	if err := v.validate.Struct(req); err != nil {
		return v.formatValidationError(err)
	}

	// Then run custom validation
	return req.Validate()
}

// validateURL validates URL format
func validateURL(fl validator.FieldLevel) bool {
	urlStr := fl.Field().String()
	if urlStr == "" {
		return false
	}

	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return false
	}

	return parsedURL.Scheme != "" && parsedURL.Host != ""
}

// formatValidationError formats validation errors into a readable format
func (v *Validator) formatValidationError(err error) error {
	var errors []string

	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrors {
			switch e.Tag() {
			case "required":
				errors = append(errors, fmt.Sprintf("field '%s' is required", strings.ToLower(e.Field())))
			case "url":
				errors = append(errors, fmt.Sprintf("field '%s' must be a valid URL", strings.ToLower(e.Field())))
			case "oneof":
				errors = append(errors, fmt.Sprintf("field '%s' must be one of: %s", strings.ToLower(e.Field()), e.Param()))
			case "min":
				errors = append(errors, fmt.Sprintf("field '%s' must be at least %s", strings.ToLower(e.Field()), e.Param()))
			case "max":
				errors = append(errors, fmt.Sprintf("field '%s' must be at most %s", strings.ToLower(e.Field()), e.Param()))
			default:
				errors = append(errors, fmt.Sprintf("field '%s' validation failed on '%s' tag", strings.ToLower(e.Field()), e.Tag()))
			}
		}
	}

	return fmt.Errorf("validation failed: %s", strings.Join(errors, ", "))
}

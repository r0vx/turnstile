package models

// ProxyConfig represents proxy configuration
type ProxyConfig struct {
	Host     string `json:"host" validate:"required"`
	Port     int    `json:"port" validate:"required,min=1,max=65535"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

// ScraperRequest represents the main request structure
type ScraperRequest struct {
	Mode      string       `json:"mode" validate:"required,oneof=source turnstile-min turnstile-max waf-session cfcookie"`
	URL       string       `json:"url" validate:"required,url"`
	Proxy     *ProxyConfig `json:"proxy,omitempty"`
	AuthToken string       `json:"authToken,omitempty"`
	SiteKey   string       `json:"siteKey,omitempty"`
}

// Validate validates the request based on mode
func (r *ScraperRequest) Validate() error {
	switch r.Mode {
	case "turnstile-min":
		if r.SiteKey == "" {
			return ErrMissingSiteKey
		}
	}
	return nil
}

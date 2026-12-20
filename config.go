package freeagent

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultBaseURL is the production FreeAgent API prefix.
const DefaultBaseURL = "https://api.freeagent.com/v2"

// Config supplies credentials and request settings to [NewClient] and
// [ExchangeAuthorizationCode]. The SDK never loads credentials from disk or the environment.
type Config struct {
	// AccessToken is required by NewClient, but not for authorization code exchange.
	AccessToken string
	// RefreshToken enables automatic refresh when both client credentials are supplied.
	RefreshToken string
	ClientID     string
	ClientSecret string
	// BaseURL is a trusted API prefix including /v2. It defaults to [DefaultBaseURL].
	BaseURL string
	// HTTPClient defaults to a client with a 30-second timeout.
	HTTPClient *http.Client
	// TokenStore optionally persists refreshed tokens, not initial code exchanges.
	TokenStore TokenStore
}

func (cfg Config) client() (*Client, error) {
	base := cfg.BaseURL
	if base == "" {
		base = DefaultBaseURL
	}
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(base, "#") {
		return nil, fmt.Errorf("invalid BaseURL: expected an absolute HTTP(S) URL without credentials, query or fragment")
	}
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	return &Client{
		HTTPClient:   httpClient,
		baseURL:      strings.TrimRight(base, "/"),
		clientID:     cfg.ClientID,
		clientSecret: cfg.ClientSecret,
		tokens:       Tokens{AccessToken: cfg.AccessToken, RefreshToken: cfg.RefreshToken},
		tokenStore:   cfg.TokenStore,
	}, nil
}

// NewClient creates a client with an access token. Supply a refresh token,
// client ID and client secret together to enable automatic refresh.
func NewClient(cfg Config) (*Client, error) {
	if cfg.AccessToken == "" {
		return nil, fmt.Errorf("access token is required")
	}
	if cfg.RefreshToken != "" && (cfg.ClientID == "" || cfg.ClientSecret == "") {
		return nil, fmt.Errorf("token refresh requires a client ID and client secret")
	}
	return cfg.client()
}

// ResourceURL builds an absolute URL for an API path relative to the client's API prefix.
func (c *Client) ResourceURL(path string) string {
	base := c.baseURL
	if base == "" {
		base = DefaultBaseURL
	}
	return base + "/" + strings.TrimLeft(path, "/")
}

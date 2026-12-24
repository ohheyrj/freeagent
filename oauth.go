package freeagent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/ohheyrj/go-freeagent/internal/endpoint"
)

// ExchangeAuthorizationCode exchanges a code for tokens without saving them.
// Set cfg.ClientID and cfg.ClientSecret and use the same redirect URI and API
// environment as the authorization request. No access token is required.
func ExchangeAuthorizationCode(ctx context.Context, cfg Config, code, redirectURI string) (Tokens, error) {
	if cfg.ClientID == "" || cfg.ClientSecret == "" || code == "" || redirectURI == "" {
		return Tokens{}, fmt.Errorf("authorization code exchange requires client ID, client secret, code and redirect URI")
	}
	c, err := cfg.client()
	if err != nil {
		return Tokens{}, err
	}
	return c.requestTokens(ctx, "exchange", url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {redirectURI}})
}

func (c *Client) refreshAccessToken(ctx context.Context, refreshToken string) (Tokens, error) {
	tokens, err := c.requestTokens(ctx, "refresh", url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refreshToken}})
	if err != nil {
		return Tokens{}, err
	}
	if tokens.RefreshToken == "" {
		tokens.RefreshToken = refreshToken
	}

	if c.tokenStore != nil {
		if err := c.tokenStore.Save(ctx, tokens); err != nil {
			return tokens, fmt.Errorf("save refreshed tokens: %w", err)
		}
	}
	return tokens, nil
}

func (c *Client) requestTokens(ctx context.Context, operation string, form url.Values) (Tokens, error) {
	if err := ctx.Err(); err != nil {
		return Tokens{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.ResourceURL(endpoint.Token), strings.NewReader(form.Encode()))
	if err != nil {
		return Tokens{}, err
	}
	req.SetBasicAuth(c.clientID, c.clientSecret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", userAgent)
	res, err := c.doAuthenticated(req)
	if err != nil {
		return Tokens{}, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return Tokens{}, fmt.Errorf("read token response: %w", err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Tokens{}, fmt.Errorf("token %s failed: %w", operation, newAPIError(res, body))
	}
	var tokens Tokens
	if err := json.Unmarshal(body, &tokens); err != nil {
		return Tokens{}, fmt.Errorf("decode token response: %w", err)
	}
	if tokens.AccessToken == "" {
		return Tokens{}, fmt.Errorf("token %s returned no access token", operation)
	}
	return tokens, nil
}

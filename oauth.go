package freeagent

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// ExchangeAuthorizationCode exchanges a code for tokens without saving them.
// Set cfg.ClientID and cfg.ClientSecret and use the same redirect URI and API
// environment as the authorization request. No access token is required.
func ExchangeAuthorizationCode(cfg Config, code, redirectURI string) (Tokens, error) {
	if cfg.ClientID == "" || cfg.ClientSecret == "" || code == "" || redirectURI == "" {
		return Tokens{}, fmt.Errorf("authorization code exchange requires client ID, client secret, code and redirect URI")
	}
	c, err := cfg.client()
	if err != nil {
		return Tokens{}, err
	}
	return c.requestTokens("exchange", url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {redirectURI}})
}

func (c *Client) refreshAccessToken() error {
	tokens, err := c.requestTokens("refresh", url.Values{"grant_type": {"refresh_token"}, "refresh_token": {c.RefreshToken}})
	if err != nil {
		return err
	}
	if tokens.RefreshToken == "" {
		tokens.RefreshToken = c.RefreshToken
	}
	c.AccessToken, c.RefreshToken = tokens.AccessToken, tokens.RefreshToken
	if c.tokenStore != nil {
		if err := c.tokenStore.Save(tokens); err != nil {
			return fmt.Errorf("save refreshed tokens: %w", err)
		}
	}
	return nil
}

func (c *Client) requestTokens(operation string, form url.Values) (Tokens, error) {
	req, err := http.NewRequest(http.MethodPost, c.ResourceURL("/token_endpoint"), strings.NewReader(form.Encode()))
	if err != nil {
		return Tokens{}, err
	}
	req.SetBasicAuth(c.ClientID, c.ClientSecret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", userAgent)
	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return Tokens{}, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return Tokens{}, fmt.Errorf("read token response: %w", err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Tokens{}, fmt.Errorf("token %s failed %d: %s", operation, res.StatusCode, body)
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

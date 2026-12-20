package freeagent

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// ExchangeAndSaveAuthorizationCode exchanges an OAuth authorization code for tokens and
// writes them to the local CLI cache. Use the same redirectURI that was supplied when
// requesting the code.
func ExchangeAndSaveAuthorizationCode(code, clientID, clientSecret, redirectURI string) error {
	tokens, err := exchangeCodeForTokens(code, clientID, clientSecret, redirectURI)
	if err != nil {
		return err
	}
	return saveTokenCache(tokens)
}

func exchangeCodeForTokens(code, clientID, clientSecret, redirectURI string) (tokenCache, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", redirectURI)

	req, err := http.NewRequest(http.MethodPost, BaseURL+"/token_endpoint", strings.NewReader(form.Encode()))
	if err != nil {
		return tokenCache{}, err
	}
	creds := base64.StdEncoding.EncodeToString([]byte(clientID + ":" + clientSecret))
	req.Header.Set("Authorization", "Basic "+creds)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", userAgent)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return tokenCache{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return tokenCache{}, fmt.Errorf("read token response: %w", err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return tokenCache{}, fmt.Errorf("token exchange failed %d: %s", res.StatusCode, body)
	}

	var data struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return tokenCache{}, err
	}
	return tokenCache{
		AccessToken:  data.AccessToken,
		RefreshToken: data.RefreshToken,
	}, nil
}

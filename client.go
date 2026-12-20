package freeagent

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

const (
	productionURL = "https://api.freeagent.com/v2"
	userAgent     = "freeagent-sdk-go"
)

// BaseURL is the API prefix used for requests and resource URLs. It defaults to
// https://api.freeagent.com/v2 and reads FREEAGENT_BASE_URL at package initialization.
var BaseURL = func() string {
	if u := os.Getenv("FREEAGENT_BASE_URL"); u != "" {
		return u
	}
	return productionURL
}()

// Client sends authenticated requests to FreeAgent. Token refresh updates its credentials
// in place. Serialize calls when sharing a client between goroutines.
type Client struct {
	HTTPClient   *http.Client
	AccessToken  string
	RefreshToken string
	ClientID     string
	ClientSecret string
}

// NewClient loads FREEAGENT_CLIENT_ID and FREEAGENT_CLIENT_SECRET from the environment. It
// uses access and refresh tokens from the local CLI cache when available, falling back to
// FREEAGENT_ACCESS_TOKEN and FREEAGENT_REFRESH_TOKEN for missing tokens.
func NewClient() (*Client, error) {
	c := &Client{
		HTTPClient:   http.DefaultClient,
		AccessToken:  os.Getenv("FREEAGENT_ACCESS_TOKEN"),
		RefreshToken: os.Getenv("FREEAGENT_REFRESH_TOKEN"),
		ClientID:     os.Getenv("FREEAGENT_CLIENT_ID"),
		ClientSecret: os.Getenv("FREEAGENT_CLIENT_SECRET"),
	}

	if cached, err := loadTokenCache(); err == nil {
		if cached.AccessToken != "" {
			c.AccessToken = cached.AccessToken
		}
		if cached.RefreshToken != "" {
			c.RefreshToken = cached.RefreshToken
		}
	}

	var missing []string
	if c.AccessToken == "" {
		missing = append(missing, "FREEAGENT_ACCESS_TOKEN")
	}
	if c.RefreshToken == "" {
		missing = append(missing, "FREEAGENT_REFRESH_TOKEN")
	}
	if c.ClientID == "" {
		missing = append(missing, "FREEAGENT_CLIENT_ID")
	}
	if c.ClientSecret == "" {
		missing = append(missing, "FREEAGENT_CLIENT_SECRET")
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing environment variables: %s", strings.Join(missing, ", "))
	}
	return c, nil
}

func (c *Client) refreshAccessToken() error {
	form := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {c.RefreshToken},
	}.Encode()

	req, err := http.NewRequest(
		http.MethodPost,
		BaseURL+"/token_endpoint",
		strings.NewReader(form),
	)
	if err != nil {
		return err
	}

	creds := base64.StdEncoding.EncodeToString([]byte(c.ClientID + ":" + c.ClientSecret))
	req.Header.Set("Authorization", "Basic "+creds)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", userAgent)

	// Do the http request
	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("read token response body: %w", err)
	}

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("token refresh failed %d: %s", res.StatusCode, string(body))
	}

	var data struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}

	if err := json.Unmarshal(body, &data); err != nil {
		return err
	}

	c.AccessToken = data.AccessToken
	if data.RefreshToken != "" {
		c.RefreshToken = data.RefreshToken
	}

	if err := saveTokenCache(tokenCache{
		AccessToken:  c.AccessToken,
		RefreshToken: c.RefreshToken,
	}); err != nil {
		return fmt.Errorf("save token cache: %w", err)
	}

	return nil
}

// DoRequest sends an authenticated request and returns the response metadata and buffered
// body on success. Use an API path beginning with a slash or a trusted absolute FreeAgent
// URL. A non-nil body is encoded as JSON. The response body has already been read and
// closed. On a 401 response, the client refreshes its tokens and retries once.
// If saving refreshed tokens fails, the client keeps them in memory
// and returns the cache error without retrying the request.
func (c *Client) DoRequest(method, path string, body any, extraHeaders ...map[string]string) (*http.Response, []byte, error) {
	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			return nil, nil, err
		}
	}

	url := path
	if !strings.HasPrefix(path, "http") {
		url = BaseURL + path
	}

	send := func() (*http.Response, error) {
		var reqBody io.Reader
		if payload != nil {
			reqBody = bytes.NewReader(payload)
		}
		req, err := http.NewRequest(method, url, reqBody)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+c.AccessToken)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", userAgent)
		for _, headers := range extraHeaders {
			for k, v := range headers {
				req.Header.Set(k, v)
			}
		}
		return c.HTTPClient.Do(req)
	}

	res, err := send()
	if err != nil {
		return nil, nil, err
	}
	if res.StatusCode == http.StatusUnauthorized {
		res.Body.Close()
		if err := c.refreshAccessToken(); err != nil {
			return nil, nil, err
		}
		res, err = send()
		if err != nil {
			return nil, nil, err
		}
	}
	defer res.Body.Close()

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("read response body: %w", err)
	}

	// check the request worked
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, nil, fmt.Errorf("api error %d %s %s: %s", res.StatusCode, method, url, string(resBody))
	}

	return res, resBody, nil
}

// APIRequest sends a request using [Client.DoRequest] and decodes the JSON response into
// out. Pass a pointer for out, or nil to discard the response.
func (c *Client) APIRequest(method, path string, body any, out any, extraHeaders ...map[string]string) error {
	_, resBody, err := c.DoRequest(method, path, body, extraHeaders...)
	if err != nil {
		return err
	}
	if out == nil || len(resBody) == 0 {
		return nil
	}
	return json.Unmarshal(resBody, out)
}

package freeagent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

const userAgent = "freeagent-sdk-go"

// Client sends authenticated requests to FreeAgent. Construct it with [NewClient].
// Its methods are safe for concurrent use. Do not copy a Client after first use
// or replace its HTTPClient during use.
type Client struct {
	HTTPClient   *http.Client
	clientID     string
	clientSecret string
	baseURL      string
	tokenStore   TokenStore

	mu      sync.Mutex
	tokens  Tokens
	refresh func() error
}

// Tokens returns a snapshot of the current access and refresh tokens.
// Changing the returned value does not change the client's credentials.
func (c *Client) Tokens() Tokens {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.tokens
}

// All requests sent with the same credentials share one refresh result, even
// if a delayed 401 arrives after another request has already rotated the tokens.
func (c *Client) credentials() (string, func() error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.refresh == nil && c.tokens.RefreshToken != "" {
		refreshToken := c.tokens.RefreshToken
		c.refresh = sync.OnceValue(func() error {
			tokens, err := c.refreshAccessToken(refreshToken)
			c.mu.Lock()
			// Keep rotated credentials even if persistence failed.
			if tokens.AccessToken != "" {
				c.tokens = tokens
			}
			c.refresh = nil
			c.mu.Unlock()
			return err
		})
	}
	return c.tokens.AccessToken, c.refresh
}

// DoRequest sends an authenticated request and returns the response metadata and buffered
// body on success. Use an API path beginning with a slash or an absolute URL on the
// configured API origin. Redirects must stay on that origin. A non-nil body is
// encoded as JSON. The response body has already been read and closed.
// With refresh credentials, a 401 triggers one refresh and retry. Non-success
// HTTP responses are returned as an [APIError].
// If saving refreshed tokens fails, the client keeps them in memory
// and returns the storage error without retrying the request.
func (c *Client) DoRequest(method, path string, body any, extraHeaders ...map[string]string) (*http.Response, []byte, error) {
	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			return nil, nil, err
		}
	}

	target, err := url.Parse(path)
	if err != nil {
		return nil, nil, err
	}
	endpoint := path
	if !target.IsAbs() {
		if strings.HasPrefix(path, "//") {
			return nil, nil, fmt.Errorf("expected an API path, not a network-path reference")
		}
		endpoint = c.ResourceURL(path)
	}

	send := func(accessToken string) (*http.Response, error) {
		var reqBody io.Reader
		if payload != nil {
			reqBody = bytes.NewReader(payload)
		}
		req, err := http.NewRequest(method, endpoint, reqBody)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+accessToken)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", userAgent)
		for _, headers := range extraHeaders {
			for k, v := range headers {
				req.Header.Set(k, v)
			}
		}
		return c.doAuthenticated(req)
	}

	accessToken, refresh := c.credentials()
	res, err := send(accessToken)
	if err != nil {
		return nil, nil, err
	}
	if res.StatusCode == http.StatusUnauthorized && refresh != nil {
		res.Body.Close()
		if err := refresh(); err != nil {
			return nil, nil, err
		}
		res, err = send(c.Tokens().AccessToken)
		if err != nil {
			return nil, nil, err
		}
	}
	defer res.Body.Close()

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("read response body: %w", err)
	}

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, nil, newAPIError(res, resBody)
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

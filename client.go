package freeagent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const userAgent = "freeagent-sdk-go"

// Client sends authenticated requests to FreeAgent. Token refresh updates its credentials
// in place. Serialize calls when sharing a client between goroutines.
type Client struct {
	HTTPClient   *http.Client
	AccessToken  string
	RefreshToken string
	ClientID     string
	ClientSecret string
	baseURL      string
	tokenStore   TokenStore
}

// DoRequest sends an authenticated request and returns the response metadata and buffered
// body on success. Use an API path beginning with a slash or a trusted absolute FreeAgent
// URL. A non-nil body is encoded as JSON. The response body has already been read and
// closed. With refresh credentials, a 401 triggers one refresh and retry.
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

	url := path
	if !strings.HasPrefix(path, "http") {
		url = c.ResourceURL(path)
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
	if res.StatusCode == http.StatusUnauthorized && c.RefreshToken != "" && c.ClientID != "" && c.ClientSecret != "" {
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

package freeagent

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestAuthenticatedOrigin(t *testing.T) {
	const base = "https://sandbox.example.test/v2"
	calls := 0
	h := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Header.Get("Authorization") != "Bearer access" {
			t.Error("missing bearer token")
		}
		return response(200, "{}"), nil
	})}
	c, err := NewClient(Config{BaseURL: base, AccessToken: "access", HTTPClient: h})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/items", base + "/items", "https://SANDBOX.example.test:443/v2/items"} {
		if err := c.APIRequest(t.Context(), "GET", path, nil, nil); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
	for _, path := range []string{DefaultBaseURL + "/items", "//other.example.test/items", "http://sandbox.example.test/items", "https://sandbox.example.test:8443/items", "https://user@sandbox.example.test/items", "https://sandbox.example.test.other.test/items"} {
		if err := c.APIRequest(t.Context(), "POST", path, struct{}{}, nil); err == nil {
			t.Errorf("accepted %s", path)
		}
	}
	if calls != 3 {
		t.Errorf("transport received %d requests, want 3", calls)
	}
}

func TestAuthenticatedRedirects(t *testing.T) {
	for _, tc := range []struct {
		name, location string
		oauth, allowed bool
	}{
		{"same origin", "/v2/next", false, true},
		{"different port", "https://api.example.test:8443/v2/next", false, false},
		{"subdomain", "https://other.api.example.test/v2/next", false, false},
		{"OAuth", "https://other.example.test/token", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			cfg := Config{BaseURL: "https://api.example.test/v2", ClientID: "id", ClientSecret: "secret", AccessToken: "access"}
			cfg.HTTPClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.Body != nil {
					r.Body.Close()
				}
				if calls == 1 {
					res := response(http.StatusTemporaryRedirect, "")
					res.Header.Set("Location", tc.location)
					return res, nil
				}
				if !tc.allowed || r.URL.Path != "/v2/next" || r.Header.Get("Authorization") != "Bearer access" {
					t.Fatal("unexpected redirected request")
				}
				return response(200, "{}"), nil
			})}
			c, err := NewClient(cfg)
			if err != nil {
				t.Fatal(err)
			}
			if tc.oauth {
				_, err = ExchangeAuthorizationCode(t.Context(), cfg, "code", "https://app.example.test/callback")
			} else {
				err = c.APIRequest(t.Context(), "GET", "/items", nil, nil)
			}
			if tc.allowed && (err != nil || calls != 2) || !tc.allowed && (err == nil || calls != 1) {
				t.Errorf("got %d calls and error %v", calls, err)
			}
		})
	}
}

func TestAPIErrorDetails(t *testing.T) {
	const body = `{"message":"private details"}`
	c := &Client{HTTPClient: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) { return response(422, body), nil })}}
	err := c.APIRequest(t.Context(), "GET", "/items?account=private", nil, nil)
	if err == nil {
		t.Fatal("expected API error")
	}
	wrapped := fmt.Errorf("fetch items: %w", err)
	var apiErr *APIError
	if !errors.As(wrapped, &apiErr) || apiErr.StatusCode != 422 || apiErr.Method != "GET" || apiErr.URL != DefaultBaseURL+"/items?account=private" || apiErr.Body != body {
		t.Fatalf("missing response details: %v", err)
	}
	if strings.Contains(wrapped.Error(), "private") {
		t.Error("error exposes query or response body")
	}
}

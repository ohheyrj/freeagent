package freeagent

import (
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

// internal/testutil imports this package, so internal tests need their own adapter.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestNewClient(t *testing.T) {
	isolateCache(t)
	t.Setenv("FREEAGENT_ACCESS_TOKEN", "env-access")
	t.Setenv("FREEAGENT_REFRESH_TOKEN", "env-refresh")
	t.Setenv("FREEAGENT_CLIENT_ID", "id")
	t.Setenv("FREEAGENT_CLIENT_SECRET", "secret")
	if err := saveTokenCache(tokenCache{AccessToken: "cached"}); err != nil {
		t.Fatal(err)
	}
	c, err := NewClient()
	if err != nil {
		t.Fatal(err)
	}
	if c.AccessToken != "cached" || c.RefreshToken != "env-refresh" || c.ClientID != "id" || c.ClientSecret != "secret" {
		t.Error("unexpected credential precedence")
	}
	t.Setenv("FREEAGENT_CLIENT_SECRET", "")
	if _, err := NewClient(); err == nil || !strings.Contains(err.Error(), "FREEAGENT_CLIENT_SECRET") {
		t.Errorf("expected missing secret error, got %v", err)
	}
}

func TestAPIRequestRefreshAndRetry(t *testing.T) {
	isolateCache(t)
	calls := 0
	c := &Client{AccessToken: "old", RefreshToken: "refresh", ClientID: "id", ClientSecret: "secret"}
	c.HTTPClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls == 2 {
			checkTokenRequest(t, r, "refresh_token")
			if r.PostForm.Get("refresh_token") != "refresh" {
				t.Fatal("wrong refresh token")
			}
			return response(200, `{"access_token":"new","refresh_token":"rotated"}`), nil
		}
		if calls > 3 {
			t.Fatal("unexpected retry")
		}
		if got := r.UserAgent(); got != "freeagent-sdk-go" {
			t.Errorf("API User-Agent = %q, want freeagent-sdk-go", got)
		}
		auth := "Bearer old"
		if calls == 3 {
			auth = "Bearer new"
		}
		if r.Method != "POST" || r.URL.String() != BaseURL+"/items" || r.Header.Get("Authorization") != auth || r.Header.Get("X-Example") != "value" || r.Header.Get("Content-Type") != "application/json" {
			t.Fatal("unexpected API request")
		}
		body, err := io.ReadAll(r.Body)
		r.Body.Close()
		if err != nil || string(body) != `{"name":"sample"}` {
			t.Fatalf("body = %s, error = %v", body, err)
		}
		if calls == 1 {
			return response(401, ""), nil
		}
		return response(200, `{"id":42}`), nil
	})}
	var out struct{ ID int }
	if err := c.APIRequest("POST", "/items", map[string]string{"name": "sample"}, &out, map[string]string{"X-Example": "value"}); err != nil {
		t.Fatal(err)
	}
	if calls != 3 || out.ID != 42 || c.RefreshToken != "rotated" {
		t.Fatal("unexpected retry result")
	}
	cached, err := loadTokenCache()
	if err != nil || cached != (tokenCache{AccessToken: "new", RefreshToken: "rotated"}) {
		t.Fatalf("refreshed tokens not cached: %v", err)
	}
}

func TestAPIRequestTokenCacheWriteFailure(t *testing.T) {
	isolateCache(t)
	path, err := tokenCachePath()
	if err != nil {
		t.Fatal(err)
	}
	// A directory at the file path blocks writes even when running as root.
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	calls := 0
	c := &Client{HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			return response(401, ""), nil
		}
		if calls != 2 || r.URL.String() != BaseURL+"/token_endpoint" {
			t.Fatal("unexpected retry after cache failure")
		}
		return response(200, `{"access_token":"new","refresh_token":"rotated"}`), nil
	})}}
	err = c.APIRequest("GET", "/items", nil, nil)
	var pathErr *os.PathError
	if !errors.As(err, &pathErr) || pathErr.Path != path || !strings.Contains(err.Error(), "save token cache") {
		t.Fatalf("expected wrapped cache write error, got %v", err)
	}
	if c.AccessToken != "new" || c.RefreshToken != "rotated" {
		t.Error("client did not retain refreshed tokens")
	}
}

func TestAPIRequestStopsAfterSecondUnauthorized(t *testing.T) {
	isolateCache(t)
	calls := 0
	c := &Client{HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		switch calls {
		case 1:
			return response(http.StatusUnauthorized, "expired"), nil
		case 2:
			if r.URL.String() != BaseURL+"/token_endpoint" {
				t.Fatalf("expected token refresh, got %s", r.URL)
			}
			return response(http.StatusOK, `{"access_token":"new"}`), nil
		case 3:
			if r.URL.String() != BaseURL+"/items" || r.Header.Get("Authorization") != "Bearer new" {
				t.Fatal("expected retry with refreshed token")
			}
			return response(http.StatusUnauthorized, "still unauthorized"), nil
		default:
			t.Fatalf("unexpected request after second 401: %s", r.URL)
			return nil, nil
		}
	})}}
	err := c.APIRequest(http.MethodGet, "/items", nil, nil)
	if calls != 3 || err == nil || !strings.Contains(err.Error(), "401") || !strings.Contains(err.Error(), "still unauthorized") {
		t.Fatalf("expected second 401 after three requests, got %v after %d", err, calls)
	}
}

func TestAPIRequestRefreshFailure(t *testing.T) {
	isolateCache(t)
	calls := 0
	c := &Client{HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			return response(401, ""), nil
		}
		if calls != 2 || r.URL.String() != BaseURL+"/token_endpoint" {
			t.Fatal("unexpected request")
		}
		return response(400, "invalid_grant"), nil
	})}}
	if err := c.APIRequest("GET", "/items", nil, nil); err == nil || !strings.Contains(err.Error(), "token refresh failed 400") {
		t.Fatalf("expected refresh error, got %v", err)
	}
}

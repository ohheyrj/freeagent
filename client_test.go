package freeagent

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"
)

// internal/testutil imports this package, so internal tests need their own adapter.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

type saveFunc func(Tokens) error

func (f saveFunc) Save(_ context.Context, tokens Tokens) error { return f(tokens) }

func refreshClient(t *testing.T, store TokenStore) *Client {
	t.Helper()
	c, err := NewClient(Config{AccessToken: "old", RefreshToken: "refresh", ClientID: "id", ClientSecret: "secret", TokenStore: store})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestAPIRequestRefreshAndRetry(t *testing.T) {

	calls := 0
	var saved []Tokens
	c := refreshClient(t, saveFunc(func(tokens Tokens) error { saved = append(saved, tokens); return nil }))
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
		if r.Method != "POST" || r.URL.String() != DefaultBaseURL+"/items" || r.Header.Get("Authorization") != auth || r.Header.Get("X-Example") != "value" || r.Header.Get("Content-Type") != "application/json" {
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
	if err := c.APIRequest(t.Context(), "POST", "/items", map[string]string{"name": "sample"}, &out, map[string]string{"X-Example": "value"}); err != nil {
		t.Fatal(err)
	}
	if calls != 3 || out.ID != 42 || c.Tokens().RefreshToken != "rotated" {
		t.Fatal("unexpected retry result")
	}
	if len(saved) != 1 || saved[0] != (Tokens{AccessToken: "new", RefreshToken: "rotated"}) {
		t.Fatal("expected one save of rotated tokens")
	}
}

func TestAPIRequestTokenStoreFailure(t *testing.T) {
	failure := errors.New("storage unavailable")
	c := refreshClient(t, saveFunc(func(Tokens) error { return failure }))
	calls := 0
	c.HTTPClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			return response(401, ""), nil
		}
		if calls != 2 || r.URL.String() != DefaultBaseURL+"/token_endpoint" {
			t.Fatal("unexpected retry after storage failure")
		}
		return response(200, `{"access_token":"new","refresh_token":"rotated"}`), nil
	})}
	err := c.APIRequest(t.Context(), "GET", "/items", nil, nil)
	if !errors.Is(err, failure) {
		t.Fatalf("expected wrapped storage error, got %v", err)
	}
	if c.Tokens() != (Tokens{AccessToken: "new", RefreshToken: "rotated"}) {
		t.Error("client did not retain refreshed tokens")
	}
}

func TestAPIRequestStopsAfterSecondUnauthorized(t *testing.T) {

	calls := 0
	c := refreshClient(t, nil)
	c.HTTPClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		switch calls {
		case 1:
			return response(http.StatusUnauthorized, "expired"), nil
		case 2:
			if r.URL.String() != DefaultBaseURL+"/token_endpoint" {
				t.Fatalf("expected token refresh, got %s", r.URL)
			}
			return response(http.StatusOK, `{"access_token":"new"}`), nil
		case 3:
			if r.URL.String() != DefaultBaseURL+"/items" || r.Header.Get("Authorization") != "Bearer new" {
				t.Fatal("expected retry with refreshed token")
			}
			return response(http.StatusUnauthorized, "still unauthorized"), nil
		default:
			t.Fatalf("unexpected request after second 401: %s", r.URL)
			return nil, nil
		}
	})}
	err := c.APIRequest(t.Context(), http.MethodGet, "/items", nil, nil)
	if c.Tokens().RefreshToken != "refresh" {
		t.Fatal("lost original refresh token")
	}
	var apiErr *APIError
	if calls != 3 || !errors.As(err, &apiErr) || apiErr.StatusCode != 401 || apiErr.Body != "still unauthorized" || strings.Contains(err.Error(), apiErr.Body) {
		t.Fatalf("expected second 401 after three requests, got %v after %d", err, calls)
	}
}

func TestAPIRequestRefreshFailure(t *testing.T) {

	calls := 0
	c := refreshClient(t, nil)
	c.HTTPClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			return response(401, ""), nil
		}
		if calls != 2 || r.URL.String() != DefaultBaseURL+"/token_endpoint" {
			t.Fatal("unexpected request")
		}
		return response(400, "invalid_grant"), nil
	})}
	var apiErr *APIError
	if err := c.APIRequest(t.Context(), "GET", "/items", nil, nil); !errors.As(err, &apiErr) || apiErr.StatusCode != 400 || apiErr.Body != "invalid_grant" || strings.Contains(err.Error(), apiErr.Body) {
		t.Fatalf("expected refresh error, got %v", err)
	}
}

func TestDoRequestInvalidInput(t *testing.T) {
	c := &Client{HTTPClient: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("unexpected HTTP request")
		return nil, nil
	})}}
	if _, _, err := c.DoRequest(t.Context(), "POST", "/items", make(chan int)); err == nil {
		t.Error("accepted unsupported JSON body")
	}
	if _, _, err := c.DoRequest(t.Context(), "GET", "/%zz", nil); err == nil {
		t.Error("accepted invalid URL")
	}
}

func TestRequestFailures(t *testing.T) {
	for _, tc := range []struct {
		name   string
		failAt int
		read   bool
	}{
		{"initial transport", 1, false},
		{"initial read", 1, true},
		{"refresh transport", 2, false},
		{"refresh read", 2, true},
		{"retry transport", 3, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := refreshClient(t, nil)
			calls := 0
			failure := errors.New("connection interrupted")
			c.HTTPClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if req.Body != nil {
					req.Body.Close()
				}
				calls++
				if calls == tc.failAt {
					if tc.read {
						return &http.Response{StatusCode: 200, Body: io.NopCloser(iotest.ErrReader(failure))}, nil
					}
					return nil, failure
				}
				if calls == 1 {
					return response(401, "expired"), nil
				}
				return response(200, `{"access_token":"new"}`), nil
			})
			err := c.APIRequest(t.Context(), "GET", "/items", nil, nil)
			if calls != tc.failAt || !errors.Is(err, failure) {
				t.Errorf("got %v after %d requests, want wrapped failure after %d", err, calls, tc.failAt)
			}
		})
	}
}

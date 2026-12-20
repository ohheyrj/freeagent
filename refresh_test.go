package freeagent

import (
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

func TestConcurrentRefresh(t *testing.T) {
	const workers = 12
	saveErr := errors.New("store unavailable")
	for _, outcome := range []string{"success", "refresh failure", "store failure"} {
		t.Run(outcome, func(t *testing.T) {
			var initial, refreshes, saves, retries atomic.Int32
			ready := make(chan struct{})
			c := refreshClient(t, saveFunc(func(tokens Tokens) error {
				saves.Add(1)
				if tokens != (Tokens{AccessToken: "new", RefreshToken: "rotated"}) {
					t.Error("wrong tokens saved")
				}
				if outcome == "store failure" {
					return saveErr
				}
				return nil
			}))
			c.HTTPClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if r.URL.Path == "/v2/token_endpoint" {
					r.Body.Close()
					refreshes.Add(1)
					if outcome == "refresh failure" {
						return response(400, "invalid_grant"), nil
					}
					return response(200, `{"access_token":"new","refresh_token":"rotated"}`), nil
				}
				if r.Header.Get("Authorization") == "Bearer old" {
					// Ensure every request has captured the old credentials before any 401 arrives.
					if initial.Add(1) == workers {
						close(ready)
					}
					select {
					case <-ready:
					case <-time.After(5 * time.Second):
						return nil, errors.New("requests did not run concurrently")
					}
					return response(401, "expired"), nil
				}
				if r.Header.Get("Authorization") != "Bearer new" {
					t.Error("wrong token on retry")
				}
				retries.Add(1)
				return response(200, "{}"), nil
			})
			results := make(chan error, workers)
			for range workers {
				go func() { results <- c.APIRequest(t.Context(), "GET", "/items", nil, nil) }()
			}
			for range workers {
				err := <-results
				switch outcome {
				case "success":
					if err != nil {
						t.Error(err)
					}
				case "refresh failure":
					var apiErr *APIError
					if !errors.As(err, &apiErr) || apiErr.StatusCode != 400 {
						t.Errorf("expected shared refresh error, got %v", err)
					}
				case "store failure":
					if !errors.Is(err, saveErr) {
						t.Errorf("expected shared storage error, got %v", err)
					}
				}
			}
			wantSaves, wantRetries := int32(1), int32(0)
			if outcome == "refresh failure" {
				wantSaves = 0
			}
			if outcome == "success" {
				wantRetries = workers
			}
			if initial.Load() != workers || refreshes.Load() != 1 || saves.Load() != wantSaves || retries.Load() != wantRetries {
				t.Errorf("initial=%d refreshes=%d saves=%d retries=%d", initial.Load(), refreshes.Load(), saves.Load(), retries.Load())
			}
		})
	}
}

func TestRefreshUsesRotatedCredentials(t *testing.T) {
	c := refreshClient(t, nil)
	refreshes := 0
	c.HTTPClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/v2/token_endpoint" {
			return response(401, "expired"), nil
		}
		checkTokenRequest(t, r, "refresh_token")
		want := []string{"refresh", "rotated"}[refreshes]
		refreshes++
		if r.PostForm.Get("refresh_token") != want {
			t.Error("wrong refresh token")
		}
		return response(200, `{"access_token":"new","refresh_token":"rotated"}`), nil
	})
	for range 2 {
		if err := c.APIRequest(t.Context(), "GET", "/items", nil, nil); err == nil {
			t.Error("expected second 401")
		}
	}
	if refreshes != 2 {
		t.Errorf("got %d refreshes, want 2", refreshes)
	}
}

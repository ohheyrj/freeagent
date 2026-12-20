package freeagent

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

func TestCanceledRequestsSkipTransport(t *testing.T) {
	cfg := Config{AccessToken: "access", ClientID: "id", ClientSecret: "secret", HTTPClient: &http.Client{
		Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			t.Fatal("unexpected HTTP request")
			return nil, nil
		}),
	}}
	c, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := c.APIRequest(ctx, "GET", "/items", nil, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("expected canceled request, got %v", err)
	}
	if _, err := ExchangeAuthorizationCode(ctx, cfg, "code", "https://app.example/callback"); !errors.Is(err, context.Canceled) {
		t.Errorf("expected canceled exchange, got %v", err)
	}
	ctx, cancel = context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancel()
	if _, _, err := c.DoRequest(ctx, "GET", "/items", nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected expired deadline, got %v", err)
	}
}

func TestPaginateStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	calls := 0
	c := &Client{HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		res := response(200, `{"items":[1]}`)
		res.Header.Set("X-Total-Count", "201")
		cancel()
		return res, nil
	})}}
	got, err := Paginate[int](ctx, c, "/items", "items")
	if calls != 1 || got != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, %v after %d requests", got, err, calls)
	}
}

type contextStore func(context.Context, Tokens) error

func (f contextStore) Save(ctx context.Context, tokens Tokens) error { return f(ctx, tokens) }

func TestCancelDuringSharedRefresh(t *testing.T) {
	ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()
	first, cancel := context.WithCancel(ctx)
	defer cancel()
	started := make(chan struct{})
	release := make(chan struct{})
	var refreshes, saves, retries atomic.Int32
	c := refreshClient(t, contextStore(func(ctx context.Context, tokens Tokens) error {
		saves.Add(1)
		if _, ok := ctx.Deadline(); !ok || ctx.Err() != nil || tokens.AccessToken != "new" {
			t.Error("expected a live, bounded store context and refreshed credentials")
		}
		return nil
	}))
	c.HTTPClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/v2/token_endpoint" {
			r.Body.Close()
			if refreshes.Add(1) != 1 {
				return nil, errors.New("duplicate token refresh")
			}
			close(started)
			select {
			case <-release:
				return response(200, `{"access_token":"new"}`), nil
			case <-r.Context().Done():
				return nil, r.Context().Err()
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		if r.Header.Get("Authorization") == "Bearer old" {
			if r.URL.Path == "/v2/second" {
				cancel()
			}
			return response(401, "expired"), nil
		}
		retries.Add(1)
		if r.URL.Path != "/v2/second" || r.Header.Get("Authorization") != "Bearer new" {
			t.Error("unexpected retry")
		}
		return response(200, "{}"), nil
	})
	firstResult := make(chan error, 1)
	go func() { firstResult <- c.APIRequest(first, "GET", "/first", nil, nil) }()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("refresh never started")
	}
	secondResult := make(chan error, 1)
	go func() { secondResult <- c.APIRequest(ctx, "GET", "/second", nil, nil) }()
	select {
	case err := <-firstResult:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("first request: expected cancellation, got %v", err)
		}
	case <-ctx.Done():
		t.Fatal("first request blocked on refresh after cancellation")
	}
	close(release)
	if err := <-secondResult; err != nil {
		t.Fatal(err)
	}
	if refreshes.Load() != 1 || saves.Load() != 1 || retries.Load() != 1 {
		t.Fatalf("refreshes=%d saves=%d retries=%d", refreshes.Load(), saves.Load(), retries.Load())
	}
}

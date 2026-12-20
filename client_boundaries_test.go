package freeagent

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type failingCloseBody struct {
	io.Reader
	err error
}

func (b failingCloseBody) Close() error { return b.err }

func TestCloseFailureBeforeRefresh(t *testing.T) {
	failure := errors.New("close failed")
	c := refreshClient(t, nil)
	calls := 0
	c.HTTPClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{
			StatusCode: http.StatusUnauthorized,
			Body:       failingCloseBody{strings.NewReader("expired"), failure},
		}, nil
	})
	_, _, err := c.DoRequest(t.Context(), http.MethodGet, "/items", nil)
	if !errors.Is(err, failure) || calls != 1 {
		t.Fatalf("got %v after %d requests, want close error with no refresh", err, calls)
	}
}

func TestRejectedOriginCloseFailure(t *testing.T) {
	failure := errors.New("close failed")
	transport := originTransport{base: &url.URL{Scheme: "https", Host: "api.example.test"}}
	req := &http.Request{
		URL:  &url.URL{Scheme: "https", Host: "other.example.test"},
		Body: failingCloseBody{strings.NewReader("{}"), failure},
	}
	res, err := transport.RoundTrip(req)
	if res != nil || !errors.Is(err, failure) || !strings.Contains(err.Error(), "configured API origin") {
		t.Fatalf("got (%v, %v), want origin rejection with close error", res, err)
	}
}

type cancelOnMarshal struct{ cancel context.CancelFunc }

func (b cancelOnMarshal) MarshalJSON() ([]byte, error) {
	b.cancel()
	return []byte(`{}`), nil
}

type cancelOnClose struct {
	io.Reader
	cancel context.CancelFunc
}

func (b cancelOnClose) Close() error {
	b.cancel()
	return nil
}

func TestDoRequestCancellationBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name      string
		wantCalls int
	}{
		{"during encoding", 0},
		{"closing unauthorized response before refresh", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			c := refreshClient(t, nil)
			calls := 0
			c.HTTPClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				if calls > tc.wantCalls {
					t.Errorf("unexpected request: %s", r.URL)
					return nil, errors.New("unexpected request")
				}
				return &http.Response{StatusCode: http.StatusUnauthorized, Body: cancelOnClose{strings.NewReader("expired"), cancel}}, nil
			})}
			var body any
			if tc.wantCalls == 0 {
				body = cancelOnMarshal{cancel}
			}
			res, data, err := c.DoRequest(ctx, http.MethodPost, "/items", body)
			if !errors.Is(err, context.Canceled) || res != nil || data != nil || calls != tc.wantCalls {
				t.Fatalf("got (%v, %q, %v) after %d requests, want cancellation after %d", res, data, err, calls, tc.wantCalls)
			}
		})
	}
}

func TestClientRequestConstructionErrors(t *testing.T) {
	c := &Client{HTTPClient: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("invalid request reached transport")
		return nil, nil
	})}}
	if _, _, err := c.DoRequest(t.Context(), "BAD METHOD", "/items", nil); err == nil || !strings.Contains(err.Error(), "invalid method") {
		t.Fatalf("invalid method: %v", err)
	}

	// Simulate a malformed internal base URL; NewClient normally validates it.
	c.baseURL = "https://api.example.test/%zz"
	_, _, err := c.DoRequest(t.Context(), http.MethodGet, "https://api.example.test/items", nil)
	if !errors.Is(err, url.EscapeError("%zz")) {
		t.Errorf("API origin: got %v, want invalid URL escape", err)
	}
	if _, err := c.refreshAccessToken(t.Context(), "refresh"); !errors.Is(err, url.EscapeError("%zz")) {
		t.Errorf("token endpoint: got %v, want invalid URL escape", err)
	}
}

func TestClientHTTPDefaultPort(t *testing.T) {
	c := &Client{baseURL: "http://api.example.test", HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Port() != "80" {
			t.Fatalf("unexpected origin: %s", r.URL)
		}
		return response(http.StatusOK, "ok"), nil
	})}}
	if _, data, err := c.DoRequest(t.Context(), http.MethodGet, "http://api.example.test:80/items", nil); err != nil || string(data) != "ok" {
		t.Fatalf("explicit default port: got %q, %v", data, err)
	}
	c.HTTPClient = &http.Client{}
	if _, _, err := c.DoRequest(t.Context(), http.MethodGet, "http://api.example.test:81/items", nil); err == nil || !strings.Contains(err.Error(), "configured API origin") {
		t.Fatalf("default transport should reject a different port, got %v", err)
	}
}

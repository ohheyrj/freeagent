// Package testutil provides HTTP fixtures for FreeAgent SDK tests.
package testutil

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
)

// Transport adapts a function to [http.RoundTripper].
type Transport func(*http.Request) (*http.Response, error)

// RoundTrip handles a single request.
func (f Transport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// MockSingleGET returns a client that expects exactly one GET to endpoint and returns response.
func MockSingleGET(t *testing.T, endpoint, response string) *freeagent.Client {
	t.Helper()
	calls := 0
	t.Cleanup(func() {
		if calls != 1 {
			t.Errorf("made %d HTTP requests, want 1", calls)
		}
	})
	return &freeagent.Client{HTTPClient: &http.Client{
		Transport: Transport(func(req *http.Request) (*http.Response, error) {
			calls++
			if req.Method != http.MethodGet || req.URL.String() != freeagent.DefaultBaseURL+endpoint || req.Body != nil {
				t.Fatalf("request = %s %s, body present = %t; want GET %s with no body", req.Method, req.URL, req.Body != nil, endpoint)
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(response))}, nil
		}),
	}}
}

// NoRequests returns a client that fails the test on any HTTP request.
func NoRequests(t *testing.T) *freeagent.Client {
	t.Helper()
	return &freeagent.Client{HTTPClient: &http.Client{
		Transport: Transport(func(req *http.Request) (*http.Response, error) {
			t.Fatalf("invalid options triggered an HTTP request: %s", req.URL)
			return nil, nil
		}),
	}}
}

// CheckGETErrors verifies required response fields and preservation of HTTP errors.
func CheckGETErrors[T any](t *testing.T, get func(context.Context, *freeagent.Client) (T, error), path, key string) {
	t.Helper()
	for _, body := range []string{"{", "{}", `{"` + key + `":null}`} {
		if _, err := get(t.Context(), MockSingleGET(t, path, body)); err == nil {
			t.Errorf("accepted invalid response %s", body)
		}
	}
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: Transport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusForbidden, Body: http.NoBody}, nil
	})}}
	_, err := get(t.Context(), c)
	var apiErr *freeagent.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
		t.Errorf("expected HTTP 403 APIError, got %v", err)
	}
}

// CheckGETByIDErrors checks invalid identifiers before testing response errors for a valid ID.
func CheckGETByIDErrors[T any](t *testing.T, get func(context.Context, *freeagent.Client, string) (T, error), path, key string) {
	t.Helper()
	for _, id := range []string{"", "-1", "1/2", "1?all=true"} {
		if _, err := get(t.Context(), NoRequests(t), id); err == nil {
			t.Errorf("accepted invalid identifier %q", id)
		}
	}
	CheckGETErrors(t, func(ctx context.Context, c *freeagent.Client) (T, error) { return get(ctx, c, "42") }, path+"/42", key)
}

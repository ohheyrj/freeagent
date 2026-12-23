package testutil

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
)

// CheckDelete verifies a single bodyless DELETE, input validation and typed API errors.
func CheckDelete(t *testing.T, remove func(context.Context, *freeagent.Client, string) error, name, id, path string) {
	t.Helper()
	for _, invalid := range []string{"", "-1", "1/2", "1?all=true"} {
		if err := remove(t.Context(), NoRequests(t), invalid); err == nil || !strings.Contains(err.Error(), "invalid "+name) {
			t.Errorf("%s %q: expected validation error, got %v", name, invalid, err)
		}
	}
	for _, status := range []int{http.StatusOK, http.StatusForbidden} {
		calls := 0
		c := &freeagent.Client{HTTPClient: &http.Client{Transport: Transport(func(r *http.Request) (*http.Response, error) {
			calls++
			if r.Method != http.MethodDelete || r.URL.String() != freeagent.DefaultBaseURL+path || r.Body != nil {
				t.Fatalf("unexpected request: %s %s, body present: %t; want DELETE %s without a body", r.Method, r.URL, r.Body != nil, path)
			}
			return &http.Response{StatusCode: status, Body: http.NoBody}, nil
		})}}
		err := remove(t.Context(), c, id)
		if calls != 1 {
			t.Errorf("made %d requests, want 1", calls)
		}
		if status == http.StatusOK {
			if err != nil {
				t.Errorf("delete %s: %v", name, err)
			}
		} else {
			var apiErr *freeagent.APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != status || apiErr.Method != http.MethodDelete {
				t.Errorf("delete %s: expected HTTP %d APIError, got %v", name, status, err)
			}
		}
	}
}

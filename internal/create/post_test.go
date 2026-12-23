package create

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestPost(t *testing.T) {
	type item struct {
		URL    string `json:"url"`
		Amount int64  `json:"amount"`
	}
	for _, tc := range []struct {
		name, body, location string
		want                 item
		fail                 bool
	}{
		{"body wins", `{"item":{"url":"body","amount":9007199254740993}}`, "header", item{"body", 9007199254740993}, false},
		{"fallback", `{"item":{"amount":42}}`, "header", item{"header", 42}, false},
		{"fields only", `{"item":{"amount":42}}`, "", item{"", 42}, false},
		{"empty", "", "header", item{"header", 0}, false},
		{"whitespace", " \n", "header", item{"header", 0}, false},
		{"null resource", `{"item":null}`, "header", item{"header", 0}, false},
		{"no body", "", "", item{}, true},
		{"missing", `{}`, "", item{}, true},
		{"null", `{"item":null}`, "", item{}, true},
		{"empty object", `{"item":{}}`, " ", item{}, true},
		{"blank URL", `{"item":{"url":""}}`, "", item{}, true},
		{"invalid JSON", `{`, "header", item{}, true},
		{"wrong shape", `{"item":[]}`, "header", item{}, true},
		{"wrong URL", `{"item":{"url":42}}`, "header", item{}, true},
		{"wrong amount", `{"item":{"amount":"bad"}}`, "header", item{}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
				calls++
				r.Body.Close()
				if r.Method != http.MethodPost || calls != 1 {
					t.Fatalf("unexpected request %d: %s", calls, r.Method)
				}
				return &http.Response{StatusCode: 201, Header: http.Header{"Location": {tc.location}}, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})}}
			got, err := Post[item](t.Context(), c, "/items", "item", struct{}{})
			if calls != 1 || got != tc.want || (err != nil) != tc.fail || (err != nil && !strings.Contains(err.Error(), "check FreeAgent before retrying")) {
				t.Fatalf("calls=%d got=%+v err=%v", calls, got, err)
			}
		})
	}
}

func TestPostPreservesAPIError(t *testing.T) {
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		r.Body.Close()
		return &http.Response{StatusCode: 422, Body: http.NoBody}, nil
	})}}
	_, err := Post[map[string]any](t.Context(), c, "/items", "item", struct{}{})
	var apiErr *freeagent.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 422 {
		t.Fatalf("got %v", err)
	}
}

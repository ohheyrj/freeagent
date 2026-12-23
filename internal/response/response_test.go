package response_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestGetCollection(t *testing.T) {
	for _, body := range []string{"", `{`, `null`, `{}`, `{"items":null}`, `{"items":[1,"bad"]}`} {
		c := testutil.MockSingleGET(t, "/items", body)
		if got, err := response.Get[[]int](t.Context(), c, "/items", "items"); err == nil || got != nil {
			t.Errorf("%q: got %v, %v", body, got, err)
		}
	}
	c := testutil.MockSingleGET(t, "/items", `{"items":[],"meta":{"count":0}}`)
	if got, err := response.Get[[]int](t.Context(), c, "/items", "items"); err != nil || got == nil || len(got) != 0 {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestGetPreservesAPIError(t *testing.T) {
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}, nil
	})}}
	_, err := response.Get[struct{}](t.Context(), c, "/items/1", "item")
	var apiErr *freeagent.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
		t.Fatalf("got %v", err)
	}
}

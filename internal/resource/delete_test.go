package resource

import (
	"context"
	"errors"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestDelete(t *testing.T) {
	remove := func(ctx context.Context, c *freeagent.Client, id string) error {
		return Delete(ctx, c, "item", "/items", id)
	}
	testutil.CheckDelete(t, remove, "item ID", "42", "/items/42")
	c := testutil.NoRequests(t)
	for _, id := range []string{"0", "18446744073709551616", "https://example.test/items/1"} {
		if err := remove(t.Context(), c, id); err == nil {
			t.Errorf("accepted invalid ID %q", id)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := remove(ctx, c, "42"); !errors.Is(err, context.Canceled) {
		t.Errorf("expected cancellation, got %v", err)
	}
}

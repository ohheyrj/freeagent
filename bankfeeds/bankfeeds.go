package bankfeeds

import (
	"context"
	"fmt"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// Get fetches a feed by its internal numeric ID, not its URL or bank account ID.
func Get(ctx context.Context, c *freeagent.Client, feedID string) (Feed, error) {
	if err := validate.ID("bank feed", feedID); err != nil {
		return Feed{}, err
	}

	path := endpoint.BankFeeds + "/" + feedID

	result, err := response.Get[Feed](ctx, c, path, "bank_feed")
	if err != nil {
		return Feed{}, fmt.Errorf("get bank feed: %w", err)
	}
	return result, nil
}

// List returns the company's bank feeds with automatic pagination.
func List(ctx context.Context, c *freeagent.Client) ([]Feed, error) {
	return freeagent.Paginate[Feed](ctx, c, endpoint.BankFeeds, "bank_feeds")
}

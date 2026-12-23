package tax

import (
	"context"
	"fmt"
	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"time"
)

// ListCorpTaxReturns lists Corporation Tax returns for the authenticated
// company with automatic pagination.
func ListCorpTaxReturns(ctx context.Context, c *freeagent.Client) ([]CorpTaxReturn, error) {
	endpoint := "/corporation_tax_returns"
	return freeagent.Paginate[CorpTaxReturn](ctx, c, endpoint, "corporation_tax_returns")
}

// GetCorpTaxReturn fetches one Corporation Tax return.
// Pass the period-end date in YYYY-MM-DD format.
func GetCorpTaxReturn(ctx context.Context, c *freeagent.Client, periodEndsOn string) (CorpTaxReturn, error) {
	if _, err := time.Parse(time.DateOnly, periodEndsOn); err != nil {
		return CorpTaxReturn{}, fmt.Errorf("invalid period-end date %q: %w", periodEndsOn, err)
	}
	endpoint := "/corporation_tax_returns/" + periodEndsOn
	result, err := response.Get[CorpTaxReturn](ctx, c, endpoint, "corporation_tax_return")
	if err != nil {
		return CorpTaxReturn{}, fmt.Errorf("fetch corporation tax return: %w", err)
	}
	return result, nil
}

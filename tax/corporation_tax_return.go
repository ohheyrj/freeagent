package tax

import (
	"context"
	"fmt"
	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"time"
)

// ListCorpTaxReturns lists Corporation Tax returns for the authenticated
// company with automatic pagination.
func ListCorpTaxReturns(ctx context.Context, c *freeagent.Client) ([]CorpTaxReturn, error) {
	return freeagent.Paginate[CorpTaxReturn](ctx, c, endpoint.CorporationTaxReturns, "corporation_tax_returns")
}

// GetCorpTaxReturn fetches one Corporation Tax return.
// Pass the period-end date in YYYY-MM-DD format.
func GetCorpTaxReturn(ctx context.Context, c *freeagent.Client, periodEndsOn string) (CorpTaxReturn, error) {
	if _, err := time.Parse(time.DateOnly, periodEndsOn); err != nil {
		return CorpTaxReturn{}, fmt.Errorf("invalid period-end date %q: %w", periodEndsOn, err)
	}
	path := endpoint.CorporationTaxReturns + "/" + periodEndsOn
	result, err := response.Get[CorpTaxReturn](ctx, c, path, "corporation_tax_return")
	if err != nil {
		return CorpTaxReturn{}, fmt.Errorf("fetch corporation tax return: %w", err)
	}
	return result, nil
}

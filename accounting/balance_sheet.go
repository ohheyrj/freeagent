package accounting

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/ohheyrj/freeagent"
)

// GetBalanceSheet returns account balances and totals as of opts.AsAtDate.
// An empty date uses FreeAgent's default.
func GetBalanceSheet(ctx context.Context, c *freeagent.Client, opts GetBalanceSheetOptions) (BalanceSheet, error) {
	if opts.AsAtDate != "" {
		if _, err := time.Parse(time.DateOnly, opts.AsAtDate); err != nil {
			return BalanceSheet{}, fmt.Errorf("invalid as-at date %q: %w", opts.AsAtDate, err)
		}
	}
	endpoint := "/accounting/balance_sheet"

	query := url.Values{}
	if opts.AsAtDate != "" {
		query.Set("as_at_date", opts.AsAtDate)
	}

	if encoded := query.Encode(); encoded != "" {
		endpoint += "?" + encoded
	}

	var result struct {
		BalanceSheet BalanceSheet `json:"balance_sheet"`
	}
	if err := c.APIRequest(ctx, http.MethodGet, endpoint, nil, &result); err != nil {
		return BalanceSheet{}, fmt.Errorf("fetch balance sheet summary: %w", err)
	}
	return result.BalanceSheet, nil
}

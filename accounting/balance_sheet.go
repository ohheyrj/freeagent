package accounting

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/response"
)

const accountingEndpoint = "/accounting"

// GetBalanceSheet returns account balances and totals as of opts.AsAtDate.
// An empty date uses FreeAgent's default.
func GetBalanceSheet(ctx context.Context, c *freeagent.Client, opts BalanceSheetOptions) (BalanceSheet, error) {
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

	result, err := response.Get[BalanceSheet](ctx, c, endpoint, "balance_sheet")
	if err != nil {
		return BalanceSheet{}, fmt.Errorf("fetch balance sheet summary: %w", err)
	}
	return result, nil
}

// GetBalanceSheetOpeningBalances returns the company's opening balance sheet.
func GetBalanceSheetOpeningBalances(ctx context.Context, c *freeagent.Client) (BalanceSheet, error) {
	path := fmt.Sprintf("%s/balance_sheet/opening_balances", accountingEndpoint)

	result, err := response.Get[BalanceSheet](ctx, c, path, "balance_sheet")
	if err != nil {
		return BalanceSheet{}, fmt.Errorf("fetch balance sheet opening balances: %w", err)
	}
	return result, nil
}

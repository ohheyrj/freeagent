package accounting

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
)

// GetBalanceSheet returns account balances and totals as of opts.AsAtDate.
// An empty date uses FreeAgent's default.
func GetBalanceSheet(ctx context.Context, c *freeagent.Client, opts BalanceSheetOptions) (BalanceSheet, error) {
	if opts.AsAtDate != "" {
		if _, err := time.Parse(time.DateOnly, opts.AsAtDate); err != nil {
			return BalanceSheet{}, fmt.Errorf("invalid as-at date %q: %w", opts.AsAtDate, err)
		}
	}
	path := endpoint.BalanceSheet

	query := url.Values{}
	if opts.AsAtDate != "" {
		query.Set("as_at_date", opts.AsAtDate)
	}

	if encoded := query.Encode(); encoded != "" {
		path += "?" + encoded
	}

	result, err := response.Get[BalanceSheet](ctx, c, path, "balance_sheet")
	if err != nil {
		return BalanceSheet{}, fmt.Errorf("fetch balance sheet summary: %w", err)
	}
	return result, nil
}

// GetBalanceSheetOpeningBalances returns the company's opening balance sheet.
func GetBalanceSheetOpeningBalances(ctx context.Context, c *freeagent.Client) (BalanceSheet, error) {
	path := endpoint.BalanceSheet + "/opening_balances"

	result, err := response.Get[BalanceSheet](ctx, c, path, "balance_sheet")
	if err != nil {
		return BalanceSheet{}, fmt.Errorf("fetch balance sheet opening balances: %w", err)
	}
	return result, nil
}

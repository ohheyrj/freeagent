package accounting

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
)

// GetTrialBalanceSummary returns trial balance rows with automatic pagination.
// The zero value of [TrialBalanceSummaryOptions] uses FreeAgent's default dates.
func GetTrialBalanceSummary(ctx context.Context, c *freeagent.Client, opts TrialBalanceSummaryOptions) ([]TrialBalanceSummaryItem, error) {
	if opts.ToDate != "" {
		if _, err := time.Parse(time.DateOnly, opts.ToDate); err != nil {
			return nil, fmt.Errorf("invalid to date %q: %w", opts.ToDate, err)
		}
	}

	if opts.FromDate != "" {
		if _, err := time.Parse(time.DateOnly, opts.FromDate); err != nil {
			return nil, fmt.Errorf("invalid from date %q: %w", opts.FromDate, err)
		}
	}

	if opts.FromDate != "" && opts.ToDate == "" {
		return nil, fmt.Errorf("to date must be specified if from date is specified")
	}

	if opts.FromDate != "" && opts.ToDate != "" {
		from, _ := time.Parse(time.DateOnly, opts.FromDate)
		to, _ := time.Parse(time.DateOnly, opts.ToDate)
		if from.After(to) {
			return nil, fmt.Errorf("from date must be on or before to date")
		}
	}

	path := endpoint.TrialBalanceSummary

	query := url.Values{}
	if opts.FromDate != "" {
		query.Set("from_date", opts.FromDate)
	}
	if opts.ToDate != "" {
		query.Set("to_date", opts.ToDate)
	}

	if encoded := query.Encode(); encoded != "" {
		path += "?" + encoded
	}

	items, err := freeagent.Paginate[TrialBalanceSummaryItem](ctx, c, path, "trial_balance_summary")
	if err != nil {
		return nil, fmt.Errorf("fetch trial balance summary: %w", err)
	}
	return items, nil
}

// GetTrialBalanceOpeningBalances returns the company's opening trial balance with automatic pagination.
func GetTrialBalanceOpeningBalances(ctx context.Context, c *freeagent.Client) ([]TrialBalanceSummaryItem, error) {
	path := endpoint.TrialBalanceSummary + "/opening_balances"

	result, err := freeagent.Paginate[TrialBalanceSummaryItem](ctx, c, path, "trial_balance_summary")
	if err != nil {
		return nil, fmt.Errorf("fetch trial balance opening balances: %w", err)
	}
	return result, nil
}

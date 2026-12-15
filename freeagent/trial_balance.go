package freeagent

import (
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// TrialBalanceSummaryItem is an account row in the trial balance. Total is a
// signed decimal string; DisplayNominalCode is the human-readable account code.
type TrialBalanceSummaryItem struct {
	Category           string `json:"category"`
	NominalCode        string `json:"nominal_code"`
	DisplayNominalCode string `json:"display_nominal_code"`
	Name               string `json:"name"`
	Total              string `json:"total"`
}

// TrialBalanceSummaryOptions specifies optional dates in YYYY-MM-DD format.
// FromDate requires ToDate and must be on or before it.
type TrialBalanceSummaryOptions struct {
	FromDate string
	ToDate   string
}

// GetTrialBalanceSummary fetches trial balance rows in one request. Pass zero
// options to use FreeAgent's default dates.
func (c *Client) GetTrialBalanceSummary(opts TrialBalanceSummaryOptions) ([]TrialBalanceSummaryItem, error) {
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

	endpoint := "/accounting/trial_balance/summary"

	query := url.Values{}
	if opts.FromDate != "" {
		query.Set("from_date", opts.FromDate)
	}
	if opts.ToDate != "" {
		query.Set("to_date", opts.ToDate)
	}

	if encoded := query.Encode(); encoded != "" {
		endpoint += "?" + encoded
	}

	var result struct {
		Items []TrialBalanceSummaryItem `json:"trial_balance_summary"`
	}
	if err := c.APIRequest(http.MethodGet, endpoint, nil, &result); err != nil {
		return nil, fmt.Errorf("fetch trial balance summary: %w", err)
	}
	return result.Items, nil
}

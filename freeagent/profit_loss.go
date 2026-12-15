package freeagent

import (
	"fmt"
	"net/http"
)

// ProfitAndLossLess is a deduction listed after operating profit in the summary.
type ProfitAndLossLess struct {
	Title string `json:"title"`
	Total string `json:"total"`
}

// ProfitAndLossSummary contains period totals and deductions. Monetary
// amounts are decimal strings.
type ProfitAndLossSummary struct {
	From                         string              `json:"from"`
	To                           string              `json:"to"`
	Income                       string              `json:"income"`
	Expenses                     string              `json:"expenses"`
	OperatingProfit              string              `json:"operating_profit"`
	RetainedProfit               string              `json:"retained_profit"`
	RetainedProfitBroughtForward string              `json:"retained_profit_brought_forward"`
	RetainedProfitCarriedForward string              `json:"retained_profit_carried_forward"`
	Less                         []ProfitAndLossLess `json:"less"`
}

// GetProfitAndLossSummary fetches the summary for FreeAgent's default period,
// the current accounting year to date.
func (c *Client) GetProfitAndLossSummary() (ProfitAndLossSummary, error) {
	var result struct {
		ProfitAndLossSummary ProfitAndLossSummary `json:"profit_and_loss_summary"`
	}
	endpoint := "/accounting/profit_and_loss/summary"
	if err := c.APIRequest(http.MethodGet, endpoint, nil, &result); err != nil {
		return ProfitAndLossSummary{}, fmt.Errorf("fetch profit and loss: %w", err)
	}
	return result.ProfitAndLossSummary, nil
}

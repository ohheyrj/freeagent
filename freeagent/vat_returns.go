package freeagent

import (
	"fmt"
	"net/http"
	"time"
)

// VATReturnPayment describes a payment or refund due on a VAT return.
// AmountDue is a signed decimal string.
type VATReturnPayment struct {
	Label     string `json:"label"`
	AmountDue string `json:"amount_due"`
	DueOn     string `json:"due_on"`
	Status    string `json:"status"`
}

// VATReturnBreakdownRow describes one numbered box on a VAT return.
// Value is a decimal string.
type VATReturnBreakdownRow struct {
	Title     string `json:"title"`
	Value     string `json:"value"`
	Key       string `json:"key"`
	BoxNumber int    `json:"box_number"`
}

// VATReturnBreakdown contains the title and box values of a VAT return.
type VATReturnBreakdown struct {
	Title string                  `json:"title"`
	Rows  []VATReturnBreakdownRow `json:"rows"`
}

// VATReturn describes a VAT period, its filing status, and any payments or refunds.
type VATReturn struct {
	URL            string              `json:"url"`
	PeriodEndsOn   string              `json:"period_ends_on"`
	PeriodStartsOn string              `json:"period_starts_on"`
	FilingDueOn    string              `json:"filing_due_on"`
	FilingStatus   string              `json:"filing_status"`
	FiledAt        string              `json:"filed_at"`
	FiledReference string              `json:"filed_reference"`
	Payments       []VATReturnPayment  `json:"payments"`
	Breakdown      *VATReturnBreakdown `json:"breakdown,omitempty"`
}

// ListVATReturns returns VAT return summaries for the authenticated company.
func (c *Client) ListVATReturns() ([]VATReturn, error) {
	endpoint := "/vat_returns"
	return Paginate[VATReturn](c, endpoint, "vat_returns")
}

// GetVATReturn fetches one VAT return, including its breakdown when available.
// Pass the period-end date in YYYY-MM-DD format.
func (c *Client) GetVATReturn(periodEndsOn string) (VATReturn, error) {
	if _, err := time.Parse(time.DateOnly, periodEndsOn); err != nil {
		return VATReturn{}, fmt.Errorf("Period Ends On not a valid date: %w", err)
	}
	endpoint := "/vat_returns/" + periodEndsOn
	var result struct {
		VATReturn VATReturn `json:"vat_return"`
	}
	if err := c.APIRequest(http.MethodGet, endpoint, nil, &result); err != nil {
		return VATReturn{}, fmt.Errorf("fetch VAT return: %w", err)
	}
	return result.VATReturn, nil
}

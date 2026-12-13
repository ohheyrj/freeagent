package freeagent

import (
	"fmt"
	"net/http"
	"time"
)

// CorpTaxReturn describes a Corporation Tax period, its filing status, and its
// payment details. AmountDue is a decimal string.
type CorpTaxReturn struct {
	URL            string `json:"url"`
	PeriodEndsOn   string `json:"period_ends_on"`
	PeriodStartsOn string `json:"period_starts_on"`
	FilingDueOn    string `json:"filing_due_on"`
	FilingStatus   string `json:"filing_status"`
	FiledAt        string `json:"filed_at"`
	FiledReference string `json:"filed_reference"`
	AmountDue      string `json:"amount_due"`
	PaymentDueOn   string `json:"payment_due_on"`
	PaymentStatus  string `json:"payment_status"`
}

// ListCorpTaxReturns lists Corporation Tax returns for the authenticated company.
func (c *Client) ListCorpTaxReturns() ([]CorpTaxReturn, error) {
	endpoint := "/corporation_tax_returns"
	return Paginate[CorpTaxReturn](c, endpoint, "corporation_tax_returns")
}

// GetCorpTaxReturn fetches one Corporation Tax return.
// Pass the period-end date in YYYY-MM-DD format.
func (c *Client) GetCorpTaxReturn(periodEndsOn string) (CorpTaxReturn, error) {
	if _, err := time.Parse(time.DateOnly, periodEndsOn); err != nil {
		return CorpTaxReturn{}, fmt.Errorf("invalid period-end date %q: %w", periodEndsOn, err)
	}
	endpoint := "/corporation_tax_returns/" + periodEndsOn
	var result struct {
		CorpTaxReturn CorpTaxReturn `json:"corporation_tax_return"`
	}
	if err := c.APIRequest(http.MethodGet, endpoint, nil, &result); err != nil {
		return CorpTaxReturn{}, fmt.Errorf("fetch corporation tax return: %w", err)
	}
	return result.CorpTaxReturn, nil
}

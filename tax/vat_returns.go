package tax

import (
	"fmt"
	"github.com/ohheyrj/freeagent"
	"net/http"
	"time"
)

// ListVATReturns returns VAT return summaries for the authenticated
// company with automatic pagination.
func ListVATReturns(c *freeagent.Client) ([]VATReturn, error) {
	endpoint := "/vat_returns"
	return freeagent.Paginate[VATReturn](c, endpoint, "vat_returns")
}

// GetVATReturn fetches one VAT return, including its breakdown when available.
// Pass the period-end date in YYYY-MM-DD format.
func GetVATReturn(c *freeagent.Client, periodEndsOn string) (VATReturn, error) {
	if _, err := time.Parse(time.DateOnly, periodEndsOn); err != nil {
		return VATReturn{}, fmt.Errorf("period ends on not a valid date: %w", err)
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

package tax

import (
	"context"
	"fmt"
	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"time"
)

// ListVATReturns returns VAT return summaries for the authenticated
// company with automatic pagination.
func ListVATReturns(ctx context.Context, c *freeagent.Client) ([]VATReturn, error) {
	return freeagent.Paginate[VATReturn](ctx, c, endpoint.VATReturns, "vat_returns")
}

// GetVATReturn fetches one VAT return, including its breakdown when available.
// Pass the period-end date in YYYY-MM-DD format.
func GetVATReturn(ctx context.Context, c *freeagent.Client, periodEndsOn string) (VATReturn, error) {
	if _, err := time.Parse(time.DateOnly, periodEndsOn); err != nil {
		return VATReturn{}, fmt.Errorf("period ends on not a valid date: %w", err)
	}
	path := endpoint.VATReturns + "/" + periodEndsOn
	result, err := response.Get[VATReturn](ctx, c, path, "vat_return")
	if err != nil {
		return VATReturn{}, fmt.Errorf("fetch VAT return: %w", err)
	}
	return result, nil
}

package payroll

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// List returns payroll periods and payments for the UK tax year ending in year.
// For example, pass 2026 for 2025/26.
func List(ctx context.Context, c *freeagent.Client, year int) (TaxYear, error) {
	if err := validate.Year(year); err != nil {
		return TaxYear{}, err
	}

	path := fmt.Sprintf(endpoint.Payroll+"/%d", year)
	return requestTaxYear(ctx, c, http.MethodGet, path)
}

// Get fetches a payroll period and its payslips. Pass the tax year ending
// year and a zero-based period number from 0 to 11.
func Get(ctx context.Context, c *freeagent.Client, year, period int) (Period, error) {
	if err := validate.Year(year); err != nil {
		return Period{}, err
	}
	if period < 0 || period > 11 {
		return Period{}, fmt.Errorf("invalid payroll period %d: must be between 0 and 11", period)
	}

	path := fmt.Sprintf(endpoint.Payroll+"/%d/%d", year, period)
	result, err := response.Get[Period](ctx, c, path, "period")
	if err != nil {
		return Period{}, fmt.Errorf("fetch payroll period: %w", err)
	}
	return result, nil
}

// SetPaymentStatus marks the payment due on paymentDate (YYYY-MM-DD) as paid
// or unpaid and returns the updated tax year. Pass the tax year's ending year
// and either [MarkAsPaid] or [MarkAsUnpaid]. Both actions change payroll records.
func SetPaymentStatus(ctx context.Context, c *freeagent.Client, year int, paymentDate string, status PaymentStatus) (TaxYear, error) {
	if err := validate.Year(year); err != nil {
		return TaxYear{}, err
	}
	if err := validate.Date("payment date", paymentDate); err != nil {
		return TaxYear{}, err
	}

	var method string
	switch status {
	case MarkAsPaid:
		method = http.MethodPut
	case MarkAsUnpaid:
		method = http.MethodGet
	default:
		return TaxYear{}, fmt.Errorf("invalid payment status %q", status)
	}
	path := fmt.Sprintf(endpoint.Payroll+"/%d/payments/%s/%s", year, paymentDate, status)
	return requestTaxYear(ctx, c, method, path)
}

func requestTaxYear(ctx context.Context, c *freeagent.Client, method, path string) (TaxYear, error) {
	var result TaxYear
	if err := c.APIRequest(ctx, method, path, nil, &result); err != nil {
		return TaxYear{}, err
	}
	if result.Periods == nil && result.Payments == nil {
		return TaxYear{}, fmt.Errorf("missing payroll periods and payments in response")
	}
	return result, nil
}

package freeagent

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
)

// Invoice describes a FreeAgent invoice. Dates use YYYY-MM-DD and monetary
// values are decimal strings.
type Invoice struct {
	URL          string        `json:"url"`
	Reference    string        `json:"reference"`
	Status       string        `json:"status"`
	ContactURL   string        `json:"contact"`
	ProjectURL   string        `json:"project"`
	DatedOn      string        `json:"dated_on"`
	DueOn        string        `json:"due_on"`
	Currency     string        `json:"currency"`
	TotalValue   string        `json:"total_value"`
	PaidValue    string        `json:"paid_value"`
	DueValue     string        `json:"due_value"`
	InvoiceItems []InvoiceItem `json:"invoice_items"`
}

// InvoiceItem is a line on a FreeAgent invoice. Quantity and Price are decimal strings.
type InvoiceItem struct {
	Description string `json:"description"`
	ItemType    string `json:"item_type"`
	Quantity    string `json:"quantity"`
	Price       string `json:"price"`
}

// ListInvoicesOptions filters the invoice list.
type ListInvoicesOptions struct {
	// View selects which invoices to return. Empty uses FreeAgent's default, "all".
	View string
}

// CreateInvoiceOptions describes the fields sent to FreeAgent to create a draft
// invoice. Contact and Project take resource URLs. Supply Contact, DatedOn
// (YYYY-MM-DD), and PaymentTermsInDays; zero days means due on receipt.
// The SDK does not fill in a date or payment terms from the CLI defaults.
type CreateInvoiceOptions struct {
	Contact              string `json:"contact"`
	Project              string `json:"project"`
	DatedOn              string `json:"dated_on"`
	PaymentTermsInDays   int    `json:"payment_terms_in_days"`
	Currency             string `json:"currency"`
	Reference            string `json:"reference,omitempty"`
	Comments             string `json:"comments,omitempty"`
	IncludeTimeslips     string `json:"include_timeslips"`
	IncludeExpenses      any    `json:"include_expenses"`
	IncludeEstimates     any    `json:"include_estimates"`
	SendNewInvoiceEmails bool   `json:"send_new_invoice_emails"`
}

// GetInvoice looks up an invoice by its internal numeric ID, not its reference.
func (c *Client) GetInvoice(id string) (Invoice, error) {
	n, err := strconv.ParseUint(id, 10, 64)
	if err != nil || n == 0 {
		return Invoice{}, fmt.Errorf("invalid invoice ID: %q: must be a positive integer", id)
	}

	var result struct {
		Invoice Invoice `json:"invoice"`
	}
	if err := c.APIRequest(http.MethodGet, "/invoices/"+id, nil, &result); err != nil {
		return Invoice{}, err
	}
	return result.Invoice, nil
}

// ListInvoices gets the complete list of invoices based on the view given.
func (c *Client) ListInvoices(opts ListInvoicesOptions) ([]Invoice, error) {
	if !validInvoiceView(opts.View) {
		return nil, fmt.Errorf("invalid invoice view %q", opts.View)
	}

	endpoint := "/invoices"
	if opts.View != "" {
		query := url.Values{"view": {opts.View}}
		endpoint += "?" + query.Encode()
	}

	return Paginate[Invoice](c, endpoint, "invoices")
}

// CreateInvoice posts a draft invoice to FreeAgent and returns the fields of
// the created invoice as a map, without the outer "invoice" wrapper.
func (c *Client) CreateInvoice(opts CreateInvoiceOptions) (map[string]any, error) {
	payload := struct {
		Invoice CreateInvoiceOptions `json:"invoice"`
	}{Invoice: opts}

	var result struct {
		Invoice map[string]any `json:"invoice"`
	}
	if err := c.APIRequest(http.MethodPost, "/invoices", payload, &result); err != nil {
		return nil, fmt.Errorf("create invoice: %w", err)
	}
	return result.Invoice, nil
}

var invoiceMonthsView = regexp.MustCompile(`^last_[1-9][0-9]*_months$`)

func validInvoiceView(view string) bool {
	switch view {
	case "", "all", "recent_open_or_overdue", "open", "overdue",
		"open_or_overdue", "draft", "paid", "scheduled_to_email",
		"thank_you_emails", "reminder_emails":
		return true
	default:
		return invoiceMonthsView.MatchString(view)
	}
}

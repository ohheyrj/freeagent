package freeagent

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// GetInvoice looks up an invoice by its internal numeric ID, not its reference.
func (c *Client) GetInvoice(id string) (Invoice, error) {
	// TODO: Move ID validation to internal/validate.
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

// GetInvoicePDF returns the raw PDF bytes for an invoice identified by its
// internal numeric ID, not its reference or resource URL.
func (c *Client) GetInvoicePDF(invoiceID string) ([]byte, error) {
	// TODO: Move ID validation to internal/validate.
	n, err := strconv.ParseUint(invoiceID, 10, 64)
	if err != nil || n == 0 {
		return nil, fmt.Errorf("invalid invoice ID %q: must be a positive integer", invoiceID)
	}

	var result struct {
		PDF struct {
			Content []byte `json:"content"`
		} `json:"pdf"`
	}
	endpoint := "/invoices/" + invoiceID + "/pdf"
	if err := c.APIRequest(http.MethodGet, endpoint, nil, &result); err != nil {
		return nil, fmt.Errorf("get invoice PDF: %w", err)
	}
	if len(result.PDF.Content) == 0 {
		return nil, fmt.Errorf("no PDF content available for invoice %s", invoiceID)
	}
	return result.PDF.Content, nil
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

func validateCreateInvoice(opts CreateInvoiceOptions) error {
	if strings.TrimSpace(opts.Contact) == "" {
		return fmt.Errorf("invoice contact is required")
	}
	if _, err := time.Parse(time.DateOnly, opts.DatedOn); err != nil {
		return fmt.Errorf("invoice dated_on must be a valid YYYY-MM-DD date")
	}
	if opts.DueOn != "" {
		if _, err := time.Parse(time.DateOnly, opts.DueOn); err != nil {
			return fmt.Errorf("invoice due_on must be a valid YYYY-MM-DD date")
		}
	}
	if opts.PaymentTermsInDays < 0 {
		return fmt.Errorf("invoice payment terms must be zero or greater")
	}
	for i, item := range opts.InvoiceItems {
		if strings.TrimSpace(item.Description) == "" {
			return fmt.Errorf("invoice item %d: description is required", i+1)
		}
		if item.ItemType == "Stock" && strings.TrimSpace(item.StockItemURL) == "" {
			return fmt.Errorf("invoice item %d: stock_item is required for Stock", i+1)
		}
		switch item.ItemType {
		case "Hours", "Days", "Weeks", "Months", "Years", "Comment":
			// Time-based lines can use project rates; comments have no price.
		default:
			if strings.TrimSpace(item.Price) == "" {
				return fmt.Errorf("invoice item %d: price is required", i+1)
			}
		}
	}
	return nil
}

// CreateInvoice posts a draft invoice to FreeAgent and returns the fields of
// the created invoice as a map, without the outer "invoice" wrapper.
// If the invoice omits its URL, the Location header supplies it when present.
func (c *Client) CreateInvoice(opts CreateInvoiceOptions) (map[string]any, error) {
	if err := validateCreateInvoice(opts); err != nil {
		return nil, err
	}
	payload := struct {
		Invoice CreateInvoiceOptions `json:"invoice"`
	}{Invoice: opts}

	var result struct {
		Invoice map[string]any `json:"invoice"`
	}
	resp, body, err := c.DoRequest(http.MethodPost, "/invoices", payload)
	if err != nil {
		return nil, fmt.Errorf("create invoice: %w", err)
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decode created invoice: %w", err)
	}
	if result.Invoice == nil {
		return nil, fmt.Errorf("missing invoice in creation response; check FreeAgent before retrying")
	}
	if invoiceURL, _ := result.Invoice["url"].(string); invoiceURL == "" && resp.Header.Get("Location") != "" {
		result.Invoice["url"] = resp.Header.Get("Location")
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

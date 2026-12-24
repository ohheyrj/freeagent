package invoices

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/create"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/resource"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// Get looks up an invoice by its internal numeric ID, not its reference.
func Get(ctx context.Context, c *freeagent.Client, id string) (Invoice, error) {
	if err := validate.ID("invoice", id); err != nil {
		return Invoice{}, err
	}

	return response.Get[Invoice](ctx, c, endpoint.Invoices+"/"+id, "invoice")
}

// GetPDF returns the raw PDF bytes for an invoice identified by its
// internal numeric ID, not its reference or resource URL.
func GetPDF(ctx context.Context, c *freeagent.Client, invoiceID string) ([]byte, error) {
	if err := validate.ID("invoice", invoiceID); err != nil {
		return nil, err
	}

	var result struct {
		PDF struct {
			Content []byte `json:"content"`
		} `json:"pdf"`
	}
	path := endpoint.Invoices + "/" + invoiceID + "/pdf"
	if err := c.APIRequest(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, fmt.Errorf("get invoice PDF: %w", err)
	}
	if len(result.PDF.Content) == 0 {
		return nil, fmt.Errorf("no PDF content available for invoice %s", invoiceID)
	}
	return result.PDF.Content, nil
}

// List gets the complete list of invoices based on the view given.
func List(ctx context.Context, c *freeagent.Client, opts ListOptions) ([]Invoice, error) {
	if !validInvoiceView(opts.View) {
		return nil, fmt.Errorf("invalid invoice view %q", opts.View)
	}

	path := endpoint.Invoices
	if opts.View != "" {
		query := url.Values{"view": {opts.View}}
		path += "?" + query.Encode()
	}

	return freeagent.Paginate[Invoice](ctx, c, path, "invoices")
}

func validateCreate(opts CreateOptions) error {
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

// Create posts a draft invoice to FreeAgent and returns the saved invoice.
// If the invoice omits its URL, the Location header supplies it when present.
// An empty response with a Location header returns only the resource URL.
func Create(ctx context.Context, c *freeagent.Client, opts CreateOptions) (Invoice, error) {
	if err := validateCreate(opts); err != nil {
		return Invoice{}, err
	}
	payload := struct {
		Invoice CreateOptions `json:"invoice"`
	}{Invoice: opts}
	return create.Post[Invoice](ctx, c, endpoint.Invoices, "invoice", payload)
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

// Delete removes an invoice by its internal numeric ID.
func Delete(ctx context.Context, c *freeagent.Client, invoiceID string) error {
	return resource.Delete(ctx, c, "invoice", endpoint.Invoices, invoiceID)
}

// GetTimeline returns the company's invoice timeline.
func GetTimeline(ctx context.Context, c *freeagent.Client) ([]TimelineItem, error) {
	path := endpoint.Invoices + "/timeline"

	result, err := response.Get[[]TimelineItem](ctx, c, path, "invoice_timeline_items")
	if err != nil {
		return nil, fmt.Errorf("get invoice timeline: %w", err)
	}
	return result, nil
}

// GetDefaultAdditionalText returns the company's default additional invoice text.
func GetDefaultAdditionalText(ctx context.Context, c *freeagent.Client) (string, error) {
	path := endpoint.Invoices + "/default_additional_text"

	result, err := response.Get[string](ctx, c, path, "default_additional_text")
	if err != nil {
		return "", fmt.Errorf("get default additional text: %w", err)
	}
	return result, nil
}

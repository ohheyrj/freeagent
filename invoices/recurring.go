package invoices

import (
	"context"
	"fmt"
	"net/url"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// ListRecurring returns recurring invoices matching opts with automatic pagination.
// Pass ListRecurringOptions{} for the default view or set ContactID to filter
// by the contact's internal numeric ID. No partial results are returned on error.
func ListRecurring(ctx context.Context, c *freeagent.Client, opts ListRecurringOptions) ([]RecurringInvoice, error) {
	query := url.Values{}
	switch opts.View {
	case "":
		// Use FreeAgent's default view.
	case "draft", "active", "inactive":
		query.Set("view", opts.View)
	default:
		return nil, fmt.Errorf("invalid recurring invoice view %q", opts.View)
	}

	if opts.ContactID != "" {
		if err := validate.ID("contact", opts.ContactID); err != nil {
			return nil, err
		}
		query.Set("contact", c.ResourceURL(endpoint.Contacts+"/"+opts.ContactID))
	}

	path := endpoint.RecurringInvoices
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	return freeagent.Paginate[RecurringInvoice](ctx, c, path, "recurring_invoices")
}

// GetRecurring fetches a recurring invoice template by its internal numeric ID,
// not the ID or reference of an invoice generated from it.
func GetRecurring(ctx context.Context, c *freeagent.Client, id string) (RecurringInvoice, error) {
	if err := validate.ID("recurring invoice", id); err != nil {
		return RecurringInvoice{}, err
	}
	return response.Get[RecurringInvoice](ctx, c, endpoint.RecurringInvoices+"/"+id, "recurring_invoice")
}

package bills

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/create"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// List returns bills matching opts with automatic pagination. Pass
// ListOptions{} for all bills without nested items.
func List(ctx context.Context, c *freeagent.Client, opts ListOptions) ([]Bill, error) {
	query := url.Values{}
	if opts.NestedBillItems {
		query.Set("nested_bill_items", "true")
	}
	if opts.ContactID != "" {
		if err := validate.ID("contact", opts.ContactID); err != nil {
			return nil, err
		}
		query.Set("contact", c.ResourceURL("/contacts/"+opts.ContactID))
	}

	if opts.ProjectID != "" {
		if err := validate.ID("project", opts.ProjectID); err != nil {
			return nil, err
		}
		query.Set("project", c.ResourceURL("/projects/"+opts.ProjectID))
	}

	switch opts.View {
	case "", "all":
		// Use FreeAgent's default view.
	case "open", "overdue", "open_or_overdue", "open_or_overdue_payments",
		"open_or_overdue_refunds", "paid", "recurring", "hire_purchase", "cis":
		query.Set("view", opts.View)
	default:
		return nil, fmt.Errorf("invalid bill view %q", opts.View)
	}

	if opts.FromDate != "" {
		query.Set("from_date", opts.FromDate)
	}
	if opts.ToDate != "" {
		query.Set("to_date", opts.ToDate)
	}
	if opts.UpdatedSince != "" {
		query.Set("updated_since", opts.UpdatedSince)
	}

	endpoint := "/bills"
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}
	return freeagent.Paginate[Bill](ctx, c, endpoint, "bills")
}

// Get fetches a bill by its internal numeric ID, not its reference or URL.
func Get(ctx context.Context, c *freeagent.Client, billID string) (Bill, error) {
	if err := validate.ID("bill", billID); err != nil {
		return Bill{}, err
	}

	endpoint := "/bills/" + billID

	result, err := response.Get[Bill](ctx, c, endpoint, "bill")
	if err != nil {
		return Bill{}, fmt.Errorf("get bill: %w", err)
	}
	return result, nil
}

// Create posts a bill with 1 to 40 items. If FreeAgent returns only a
// Location header, the returned bill contains just its URL.
func Create(ctx context.Context, c *freeagent.Client, opts CreateOptions) (Bill, error) {
	if err := validateCreate(opts); err != nil {
		return Bill{}, err
	}
	payload := struct {
		Bill CreateOptions `json:"bill"`
	}{Bill: opts}
	return create.Post[Bill](ctx, c, "/bills", "bill", payload)
}

// Update changes a bill by its internal numeric ID. It sends only the supplied
// fields and does not fetch the bill before or after the update.
func Update(ctx context.Context, c *freeagent.Client, billID string, opts UpdateOptions) error {
	if err := validate.ID("bill", billID); err != nil {
		return err
	}
	if err := validateUpdate(opts); err != nil {
		return err
	}
	payload := struct {
		Bill UpdateOptions `json:"bill"`
	}{Bill: opts}
	if err := c.APIRequest(ctx, http.MethodPut, "/bills/"+billID, payload, nil); err != nil {
		return fmt.Errorf("update bill: %w", err)
	}
	return nil
}

// Delete removes a bill by its internal numeric ID without prompting for confirmation.
func Delete(ctx context.Context, c *freeagent.Client, billID string) error {
	if err := validate.ID("bill", billID); err != nil {
		return err
	}

	if err := c.APIRequest(ctx, http.MethodDelete, "/bills/"+billID, nil, nil); err != nil {
		return fmt.Errorf("delete bill: %w", err)
	}
	return nil
}

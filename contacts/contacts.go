package contacts

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ohheyrj/freeagent"
	"github.com/ohheyrj/freeagent/internal/validate"
)

// Get fetches a contact by its positive numeric ID, not its resource URL.
func Get(ctx context.Context, c *freeagent.Client, contactID string) (Contact, error) {
	if err := validate.ID("contact", contactID); err != nil {
		return Contact{}, err
	}

	var result struct {
		Contact Contact `json:"contact"`
	}
	endpoint := "/contacts/" + contactID
	if err := c.APIRequest(ctx, http.MethodGet, endpoint, nil, &result); err != nil {
		return Contact{}, fmt.Errorf("fetch contact: %w", err)
	}
	return result.Contact, nil
}

// List returns contacts matching opts, fetching all pages automatically.
func List(ctx context.Context, c *freeagent.Client, opts ListOptions) ([]Contact, error) {
	endpoint := "/contacts"
	switch opts.View {
	case "":
		// Let FreeAgent use its default view.
	case "all", "active", "clients", "suppliers", "active_projects",
		"completed_projects", "open_clients", "open_suppliers", "hidden":
		endpoint += "?view=" + opts.View
	default:
		return nil, fmt.Errorf("invalid contact view %q", opts.View)
	}

	return freeagent.Paginate[Contact](ctx, c, endpoint, "contacts")
}

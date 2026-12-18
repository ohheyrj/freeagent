package freeagent

import (
	"fmt"
	"net/http"
	"strconv"
)

// Contact identifies a FreeAgent contact by its resource URL and name.
type Contact struct {
	URL              string `json:"url"`
	OrganisationName string `json:"organisation_name"`
	FirstName        string `json:"first_name"`
	LastName         string `json:"last_name"`
}

// GetContact fetches a contact by its positive numeric ID, not its resource URL.
func (c *Client) GetContact(contactID string) (Contact, error) {
	// TODO: Move ID validation to internal/validate.
	n, err := strconv.ParseUint(contactID, 10, 64)
	if err != nil || n == 0 {
		return Contact{}, fmt.Errorf("invalid contact ID %q: must be a positive integer", contactID)
	}

	var result struct {
		Contact Contact `json:"contact"`
	}
	endpoint := "/contacts/" + contactID
	if err := c.APIRequest(http.MethodGet, endpoint, nil, &result); err != nil {
		return Contact{}, fmt.Errorf("fetch contact: %w", err)
	}
	return result.Contact, nil
}

// ListContactsOptions filters which contacts are returned.
type ListContactsOptions struct {
	// View selects which contacts to return. Empty uses FreeAgent's default,
	// "active". Use "all" to include hidden contacts.
	View string
}

// ListContacts returns all pages of contacts matching opts.
func (c *Client) ListContacts(opts ListContactsOptions) ([]Contact, error) {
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

	return Paginate[Contact](c, endpoint, "contacts")
}

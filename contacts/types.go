package contacts

import (
	"fmt"
	"net/url"
	"path"
	"strconv"
)

// Contact identifies a FreeAgent contact by its resource URL and name.
type Contact struct {
	URL              string `json:"url"`
	OrganisationName string `json:"organisation_name"`
	FirstName        string `json:"first_name"`
	LastName         string `json:"last_name"`
}

// ID extracts the internal numeric ID from the contact's URL without an HTTP request.
func (c Contact) ID() (string, error) {
	parsed, err := url.Parse(c.URL)
	if err != nil {
		return "", fmt.Errorf("parse contact URL: %w", err)
	}
	id := path.Base(parsed.Path)
	// TODO: Move ID validation to internal/validate.
	if n, err := strconv.ParseUint(id, 10, 64); err != nil || n == 0 {
		return "", fmt.Errorf("invalid contact ID %q: must be a positive integer", id)
	}
	return id, nil
}

// ListOptions filters which contacts are returned.
type ListOptions struct {
	// View selects which contacts to return. Empty uses FreeAgent's default,
	// "active". Other views are "all", "clients", "suppliers", "active_projects",
	// "completed_projects", "open_clients", "open_suppliers" and "hidden".
	// Use "all" to include hidden contacts.
	View string
}

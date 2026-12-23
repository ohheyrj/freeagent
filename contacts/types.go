package contacts

import "github.com/ohheyrj/go-freeagent/internal/validate"

// Contact identifies a FreeAgent contact by its resource URL and name.
type Contact struct {
	URL              string `json:"url"`
	OrganisationName string `json:"organisation_name"`
	FirstName        string `json:"first_name"`
	LastName         string `json:"last_name"`
}

// ID extracts the internal numeric ID from the contact's URL without an HTTP request.
func (c Contact) ID() (string, error) {
	return validate.IDFromURL("contact", c.URL)
}

// ListOptions filters which contacts are returned.
type ListOptions struct {
	// View selects which contacts to return. Empty uses FreeAgent's default,
	// "active". Other views are "all", "clients", "suppliers", "active_projects",
	// "completed_projects", "open_clients", "open_suppliers" and "hidden".
	// Use "all" to include hidden contacts.
	View string
}

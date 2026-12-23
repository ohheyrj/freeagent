package projects

import "github.com/ohheyrj/go-freeagent/internal/validate"

// Project describes a FreeAgent project. ContactURL identifies its associated contact.
type Project struct {
	URL        string `json:"url"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	ContactURL string `json:"contact"`
	Currency   string `json:"currency"`
}

// ID extracts the internal numeric ID from the project's URL without an HTTP request.
func (p Project) ID() (string, error) {
	return validate.IDFromURL("project", p.URL)
}

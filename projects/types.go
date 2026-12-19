package projects

import (
	"fmt"
	"net/url"
	"path"
	"strconv"
)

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
	parsed, err := url.Parse(p.URL)
	if err != nil {
		return "", fmt.Errorf("parse project URL: %w", err)
	}
	id := path.Base(parsed.Path)
	// TODO: Move ID validation to internal/validate.
	if n, err := strconv.ParseUint(id, 10, 64); err != nil || n == 0 {
		return "", fmt.Errorf("invalid project ID %q: must be a positive integer", id)
	}
	return id, nil
}

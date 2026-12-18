package users

import (
	"fmt"
	"net/url"
	"path"
	"strconv"
)

// User identifies a FreeAgent user by resource URL and name.
type User struct {
	URL       string `json:"url"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// ID extracts the internal numeric ID from the user's URL without an HTTP request.
func (u User) ID() (string, error) {
	parsed, err := url.Parse(u.URL)
	if err != nil {
		return "", fmt.Errorf("parse user URL: %w", err)
	}
	id := path.Base(parsed.Path)
	// TODO: Move ID validation to internal/validate.
	if n, err := strconv.ParseUint(id, 10, 64); err != nil || n == 0 {
		return "", fmt.Errorf("invalid user ID %q: must be a positive integer", id)
	}
	return id, nil
}

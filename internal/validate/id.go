// Package validate provides shared input validation for the FreeAgent SDK.
package validate

import (
	"fmt"
	"net/url"
	"path"
	"strconv"
)

// ID validates that id is a positive integer.
// The resource name is used in the error message.
func ID(resource, id string) error {
	if n, err := strconv.ParseUint(id, 10, 64); err != nil || n == 0 {
		return fmt.Errorf("invalid %s ID %q: must be a positive integer", resource, id)
	}
	return nil
}

// IDFromURL extracts and validates the internal numeric ID from a resource URL.
func IDFromURL(resource, rawURL string) (string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("parse %s URL: %w", resource, err)
	}
	id := path.Base(parsed.Path)
	if err := ID(resource, id); err != nil {
		return "", err
	}
	return id, nil
}

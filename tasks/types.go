package tasks

import (
	"fmt"
	"net/url"
	"path"
	"strconv"
)

// Task describes a FreeAgent task. ProjectURL identifies its associated project.
type Task struct {
	URL        string `json:"url"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	ProjectURL string `json:"project"`
}

// ID extracts the internal numeric ID from the task's URL without an HTTP request.
func (t Task) ID() (string, error) {
	parsed, err := url.Parse(t.URL)
	if err != nil {
		return "", fmt.Errorf("parse task URL: %w", err)
	}
	id := path.Base(parsed.Path)
	// TODO: Move ID validation to internal/validate.
	if n, err := strconv.ParseUint(id, 10, 64); err != nil || n == 0 {
		return "", fmt.Errorf("invalid task ID %q: must be a positive integer", id)
	}
	return id, nil
}

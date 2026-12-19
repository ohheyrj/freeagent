package tasks

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/ohheyrj/freeagent"
)

// List returns all pages of tasks for an internal numeric project ID.
// Pass an empty string to list tasks across projects.
func List(c *freeagent.Client, projectID string) ([]Task, error) {
	endpoint := "/tasks"
	if projectID != "" {
		// TODO: Move ID validation to internal/validate.
		// Currently accepts zero and negative IDs.
		if _, err := strconv.Atoi(projectID); err != nil {
			return nil, fmt.Errorf("invalid project ID %q: must be numeric", projectID)
		}
		query := url.Values{}
		query.Set("project", freeagent.BaseURL+"/projects/"+projectID)
		endpoint += "?" + query.Encode()
	}
	return freeagent.Paginate[Task](c, endpoint, "tasks")
}

// FetchNames lists tasks across projects and maps each task URL to its name.
func FetchNames(c *freeagent.Client) (map[string]string, error) {
	tasks, err := List(c, "")
	if err != nil {
		return nil, err
	}
	m := make(map[string]string, len(tasks))
	for _, t := range tasks {
		m[t.URL] = t.Name
	}
	return m, nil
}

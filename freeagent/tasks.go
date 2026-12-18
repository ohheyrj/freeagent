package freeagent

import (
	"fmt"
	"net/url"
	"strconv"
)

// ListTasks returns tasks for the given numeric project ID. Pass an empty string to list
// tasks across projects.
func (c *Client) ListTasks(projectID string) ([]Task, error) {
	endpoint := "/tasks"
	if projectID != "" {
		// TODO: Move ID validation to internal/validate.
		// Currently accepts zero and negative IDs.
		if _, err := strconv.Atoi(projectID); err != nil {
			return nil, fmt.Errorf("invalid project ID %q: must be numeric", projectID)
		}
		query := url.Values{}
		query.Set("project", BaseURL+"/projects/"+projectID)
		endpoint += "?" + query.Encode()
	}
	return Paginate[Task](c, endpoint, "tasks")
}

// Task describes a FreeAgent task. ProjectURL identifies its associated project.
type Task struct {
	URL        string `json:"url"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	ProjectURL string `json:"project"`
}

// FetchTaskNames lists tasks across projects and maps each task URL to its name.
func FetchTaskNames(c *Client) (map[string]string, error) {
	tasks, err := c.ListTasks("")
	if err != nil {
		return nil, err
	}
	m := make(map[string]string, len(tasks))
	for _, t := range tasks {
		m[t.URL] = t.Name
	}
	return m, nil
}

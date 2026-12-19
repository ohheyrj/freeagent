package tasks

import (
	"net/url"

	"github.com/ohheyrj/freeagent"
	"github.com/ohheyrj/freeagent/internal/validate"
)

// List returns all pages of tasks for a positive numeric project ID.
// Pass an empty string to list tasks across projects.
func List(c *freeagent.Client, projectID string) ([]Task, error) {
	endpoint := "/tasks"
	if projectID != "" {
		if err := validate.ID("project", projectID); err != nil {
			return nil, err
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

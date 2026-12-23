package tasks

import (
	"context"
	"net/url"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// List returns all pages of tasks for a positive numeric project ID.
// Pass an empty string to list tasks across projects.
func List(ctx context.Context, c *freeagent.Client, projectID string) ([]Task, error) {
	endpoint := "/tasks"
	if projectID != "" {
		if err := validate.ID("project", projectID); err != nil {
			return nil, err
		}
		query := url.Values{}
		query.Set("project", c.ResourceURL("/projects/"+projectID))
		endpoint += "?" + query.Encode()
	}
	return freeagent.Paginate[Task](ctx, c, endpoint, "tasks")
}

// FetchNames lists tasks across projects and maps each task URL to its name.
func FetchNames(ctx context.Context, c *freeagent.Client) (map[string]string, error) {
	tasks, err := List(ctx, c, "")
	if err != nil {
		return nil, err
	}
	m := make(map[string]string, len(tasks))
	for _, t := range tasks {
		m[t.URL] = t.Name
	}
	return m, nil
}

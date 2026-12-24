package tasks

import (
	"context"
	"fmt"
	"net/url"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/resource"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// List returns all pages of tasks for a positive numeric project ID.
// Pass an empty string to list tasks across projects.
func List(ctx context.Context, c *freeagent.Client, projectID string) ([]Task, error) {
	path := endpoint.Tasks
	if projectID != "" {
		if err := validate.ID("project", projectID); err != nil {
			return nil, err
		}
		query := url.Values{}
		query.Set("project", c.ResourceURL(endpoint.Projects+"/"+projectID))
		path += "?" + query.Encode()
	}
	return freeagent.Paginate[Task](ctx, c, path, "tasks")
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

// Delete removes a task by its internal numeric ID.
func Delete(ctx context.Context, c *freeagent.Client, taskID string) error {
	return resource.Delete(ctx, c, "task", endpoint.Tasks, taskID)
}

// Get fetches a task by its internal numeric ID, not its resource URL.
func Get(ctx context.Context, c *freeagent.Client, taskID string) (Task, error) {
	if err := validate.ID("task", taskID); err != nil {
		return Task{}, err
	}

	path := endpoint.Tasks + "/" + taskID

	result, err := response.Get[Task](ctx, c, path, "task")
	if err != nil {
		return Task{}, fmt.Errorf("get task: %w", err)
	}
	return result, nil
}

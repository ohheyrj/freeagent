package freeagent

import (
	"fmt"
	"net/url"
	"strconv"
)

func (c *Client) ListTasks(projectID string) ([]Task, error) {
	endpoint := "/tasks"
	if projectID != "" {
		if _, err := strconv.Atoi(projectID); err != nil {
			return nil, fmt.Errorf("invalid project ID %q: must be numeric", projectID)
		}
		query := url.Values{}
		query.Set("project", BaseURL+"/projects/"+projectID)
		endpoint += "?" + query.Encode()
	}
	return Paginate[Task](c, endpoint, "tasks")
}

type Task struct {
	URL        string `json:"url"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	ProjectURL string `json:"project"`
}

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

package freeagent

import (
	"fmt"
	"net/http"
)

// ListProjects returns projects for the given view. Use "active", "completed",
// "cancelled", or "hidden". An empty view uses the FreeAgent default.
func (c *Client) ListProjects(view string) ([]Project, error) {
	endpoint := "/projects"
	switch view {
	case "":
		// Use FreeAgent's default view.
	case "active", "completed", "cancelled", "hidden":
		endpoint += "?view=" + view
	default:
		return nil, fmt.Errorf("invalid view %q (must be active, completed, cancelled, or hidden)", view)
	}
	return Paginate[Project](c, endpoint, "projects")
}

// Project describes a FreeAgent project, including its status, contact URL,
// and currency.
type Project struct {
	URL        string `json:"url"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	ContactURL string `json:"contact"`
	Currency   string `json:"currency"`
}

// FetchProjectNames lists projects in the default view and maps each project URL to its
// name.
func FetchProjectNames(c *Client) (map[string]string, error) {
	projects, err := c.ListProjects("")
	if err != nil {
		return nil, err
	}
	m := make(map[string]string, len(projects))
	for _, p := range projects {
		m[p.URL] = p.Name
	}
	return m, nil
}

// GetProject fetches a project by its internal numeric ID, not its resource URL.
func (c *Client) GetProject(ProjectID string) (Project, error) {
	var result struct {
		Project Project `json:"project"`
	}
	endpoint := "/projects/" + ProjectID
	if err := c.APIRequest(http.MethodGet, endpoint, nil, &result); err != nil {
		return Project{}, fmt.Errorf("fetch project: %w", err)
	}
	return result.Project, nil
}

package projects

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/ohheyrj/freeagent"
)

// List returns all pages of projects for the given view. Use "active", "completed",
// "cancelled", or "hidden". An empty view uses the FreeAgent default.
func List(c *freeagent.Client, view string) ([]Project, error) {
	endpoint := "/projects"
	switch view {
	case "":
		// Use FreeAgent's default view.
	case "active", "completed", "cancelled", "hidden":
		endpoint += "?view=" + view
	default:
		return nil, fmt.Errorf("invalid view %q (must be active, completed, cancelled, or hidden)", view)
	}
	return freeagent.Paginate[Project](c, endpoint, "projects")
}

// FetchNames lists projects in the default view and maps each
// project URL to its name.
func FetchNames(c *freeagent.Client) (map[string]string, error) {
	projects, err := List(c, "")
	if err != nil {
		return nil, err
	}
	m := make(map[string]string, len(projects))
	for _, p := range projects {
		m[p.URL] = p.Name
	}
	return m, nil
}

// Get fetches a project by its positive numeric ID, not its resource URL.
func Get(c *freeagent.Client, projectID string) (Project, error) {
	// TODO: Move ID validation to internal/validate.
	if n, err := strconv.ParseUint(projectID, 10, 64); err != nil || n == 0 {
		return Project{}, fmt.Errorf("invalid project ID %q: must be a positive integer", projectID)
	}
	var result struct {
		Project Project `json:"project"`
	}
	endpoint := "/projects/" + projectID
	if err := c.APIRequest(http.MethodGet, endpoint, nil, &result); err != nil {
		return Project{}, fmt.Errorf("fetch project: %w", err)
	}
	return result.Project, nil
}

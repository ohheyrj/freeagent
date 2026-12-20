package projects

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ohheyrj/freeagent"
	"github.com/ohheyrj/freeagent/internal/validate"
)

// List returns all pages of projects for the given view. Use "active", "completed",
// "cancelled", or "hidden". An empty view uses the FreeAgent default.
func List(ctx context.Context, c *freeagent.Client, view string) ([]Project, error) {
	endpoint := "/projects"
	switch view {
	case "":
		// Use FreeAgent's default view.
	case "active", "completed", "cancelled", "hidden":
		endpoint += "?view=" + view
	default:
		return nil, fmt.Errorf("invalid view %q (must be active, completed, cancelled, or hidden)", view)
	}
	return freeagent.Paginate[Project](ctx, c, endpoint, "projects")
}

// FetchNames lists projects in the default view and maps each
// project URL to its name.
func FetchNames(ctx context.Context, c *freeagent.Client) (map[string]string, error) {
	projects, err := List(ctx, c, "")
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
func Get(ctx context.Context, c *freeagent.Client, projectID string) (Project, error) {
	if err := validate.ID("project", projectID); err != nil {
		return Project{}, err
	}
	var result struct {
		Project Project `json:"project"`
	}
	endpoint := "/projects/" + projectID
	if err := c.APIRequest(ctx, http.MethodGet, endpoint, nil, &result); err != nil {
		return Project{}, fmt.Errorf("fetch project: %w", err)
	}
	return result.Project, nil
}

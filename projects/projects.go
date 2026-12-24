package projects

import (
	"context"
	"fmt"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/resource"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// List returns all pages of projects for the given view. Use "active", "completed",
// "cancelled", or "hidden". An empty view uses the FreeAgent default.
func List(ctx context.Context, c *freeagent.Client, view string) ([]Project, error) {
	path := endpoint.Projects
	switch view {
	case "":
		// Use FreeAgent's default view.
	case "active", "completed", "cancelled", "hidden":
		path += "?view=" + view
	default:
		return nil, fmt.Errorf("invalid view %q (must be active, completed, cancelled, or hidden)", view)
	}
	return freeagent.Paginate[Project](ctx, c, path, "projects")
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
	path := endpoint.Projects + "/" + projectID
	result, err := response.Get[Project](ctx, c, path, "project")
	if err != nil {
		return Project{}, fmt.Errorf("fetch project: %w", err)
	}
	return result, nil
}

// Delete removes a project by its internal numeric ID.
func Delete(ctx context.Context, c *freeagent.Client, projectID string) error {
	return resource.Delete(ctx, c, "project", endpoint.Projects, projectID)
}

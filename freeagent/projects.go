package freeagent

import "fmt"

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

type Project struct {
	URL    string `json:"url"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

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

package timeslips

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/create"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/resource"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// List returns time entries matching opts. Pass ListOptions{} to use the
// default view with no additional filters. Non-empty user, project, and task
// filters must be positive numeric IDs.
func List(ctx context.Context, c *freeagent.Client, opts ListOptions) ([]Timeslip, error) {
	query := url.Values{}
	switch opts.View {
	case "":
		// Use FreeAgent's default view.
	case "all", "unbilled", "running":
		query.Set("view", opts.View)
	default:
		return nil, fmt.Errorf("invalid view %q (must be all, running or unbilled)", opts.View)
	}

	if opts.UserID != "" {
		if err := validate.ID("user", opts.UserID); err != nil {
			return nil, err
		}
		query.Set("user", c.ResourceURL(endpoint.Users+"/"+opts.UserID))
	}
	if opts.ProjectID != "" {
		if err := validate.ID("project", opts.ProjectID); err != nil {
			return nil, err
		}
		query.Set("project", c.ResourceURL(endpoint.Projects+"/"+opts.ProjectID))
	}
	if opts.TaskID != "" {
		if err := validate.ID("task", opts.TaskID); err != nil {
			return nil, err
		}
		query.Set("task", c.ResourceURL(endpoint.Tasks+"/"+opts.TaskID))
	}
	if opts.FromDate != "" {
		query.Set("from_date", opts.FromDate)
	}
	if opts.ToDate != "" {
		query.Set("to_date", opts.ToDate)
	}

	path := endpoint.Timeslips
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	return freeagent.Paginate[Timeslip](ctx, c, path, "timeslips")
}

// Create creates a time entry and returns the saved timeslip.
// User, project, and task IDs are required and must be positive integers.
// An empty response with a Location header returns only the resource URL.
func Create(ctx context.Context, c *freeagent.Client, opts CreateOptions) (Timeslip, error) {
	if err := validate.ID("user", opts.UserID); err != nil {
		return Timeslip{}, err
	}
	if err := validate.ID("project", opts.ProjectID); err != nil {
		return Timeslip{}, err
	}
	if err := validate.ID("task", opts.TaskID); err != nil {
		return Timeslip{}, err
	}

	fields := map[string]string{
		"user":     c.ResourceURL(endpoint.Users + "/" + opts.UserID),
		"project":  c.ResourceURL(endpoint.Projects + "/" + opts.ProjectID),
		"task":     c.ResourceURL(endpoint.Tasks + "/" + opts.TaskID),
		"dated_on": opts.DatedOn,
		"hours":    opts.Hours,
	}
	if opts.Comment != "" {
		fields["comment"] = opts.Comment
	}
	payload := map[string]map[string]string{"timeslip": fields}
	return create.Post[Timeslip](ctx, c, endpoint.Timeslips, "timeslip", payload)
}

// Update updates a time entry by positive numeric ID and returns the saved timeslip.
// At least one field is required. Non-nil user, project, and task IDs must
// point to positive numeric IDs.
func Update(ctx context.Context, c *freeagent.Client, id string, opts UpdateOptions) (Timeslip, error) {
	path, err := timeslipEndpoint(id)
	if err != nil {
		return Timeslip{}, err
	}

	fields := map[string]string{}
	if opts.UserID != nil {
		if err := validate.ID("user", *opts.UserID); err != nil {
			return Timeslip{}, err
		}
		fields["user"] = c.ResourceURL(endpoint.Users + "/" + *opts.UserID)
	}
	if opts.ProjectID != nil {
		if err := validate.ID("project", *opts.ProjectID); err != nil {
			return Timeslip{}, err
		}
		fields["project"] = c.ResourceURL(endpoint.Projects + "/" + *opts.ProjectID)
	}
	if opts.TaskID != nil {
		if err := validate.ID("task", *opts.TaskID); err != nil {
			return Timeslip{}, err
		}
		fields["task"] = c.ResourceURL(endpoint.Tasks + "/" + *opts.TaskID)
	}
	if opts.DatedOn != nil {
		fields["dated_on"] = *opts.DatedOn
	}
	if opts.Hours != nil {
		fields["hours"] = *opts.Hours
	}
	if opts.Comment != nil {
		fields["comment"] = *opts.Comment
	}
	if len(fields) == 0 {
		return Timeslip{}, fmt.Errorf("at least one timeslip field must be provided")
	}
	payload := map[string]map[string]string{"timeslip": fields}
	var result struct {
		Timeslip Timeslip `json:"timeslip"`
	}
	if err := c.APIRequest(ctx, http.MethodPut, path, payload, &result); err != nil {
		return Timeslip{}, err
	}
	return result.Timeslip, nil
}

// Delete deletes a time entry by positive numeric ID without prompting for confirmation.
func Delete(ctx context.Context, c *freeagent.Client, id string) error {
	return resource.Delete(ctx, c, "timeslip", endpoint.Timeslips, id)
}

func timeslipEndpoint(id string) (string, error) {
	if err := validate.ID("timeslip", id); err != nil {
		return "", err
	}
	return endpoint.Timeslips + "/" + id, nil
}

// Get fetches a timeslip by its internal numeric ID, not its resource URL.
func Get(ctx context.Context, c *freeagent.Client, timeslipID string) (Timeslip, error) {
	if err := validate.ID("timeslip", timeslipID); err != nil {
		return Timeslip{}, err
	}

	path := endpoint.Timeslips + "/" + timeslipID

	result, err := response.Get[Timeslip](ctx, c, path, "timeslip")
	if err != nil {
		return Timeslip{}, fmt.Errorf("get timeslip: %w", err)
	}
	return result, nil
}

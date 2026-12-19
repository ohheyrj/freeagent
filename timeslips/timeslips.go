package timeslips

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/ohheyrj/freeagent"
)

// List returns time entries matching opts. Pass ListOptions{} to use the
// default view with no additional filters.
func List(c *freeagent.Client, opts ListOptions) ([]Timeslip, error) {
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
		query.Set("user", freeagent.BaseURL+"/users/"+opts.UserID)
	}
	if opts.ProjectID != "" {
		query.Set("project", freeagent.BaseURL+"/projects/"+opts.ProjectID)
	}
	if opts.TaskID != "" {
		query.Set("task", freeagent.BaseURL+"/tasks/"+opts.TaskID)
	}
	if opts.FromDate != "" {
		query.Set("from_date", opts.FromDate)
	}
	if opts.ToDate != "" {
		query.Set("to_date", opts.ToDate)
	}

	endpoint := "/timeslips"
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}
	return freeagent.Paginate[Timeslip](c, endpoint, "timeslips")
}

// Create creates a time entry and returns the saved timeslip.
func Create(c *freeagent.Client, opts CreateOptions) (Timeslip, error) {
	fields := map[string]string{
		"user":     freeagent.BaseURL + "/users/" + opts.UserID,
		"project":  freeagent.BaseURL + "/projects/" + opts.ProjectID,
		"task":     freeagent.BaseURL + "/tasks/" + opts.TaskID,
		"dated_on": opts.DatedOn,
		"hours":    opts.Hours,
	}
	if opts.Comment != "" {
		fields["comment"] = opts.Comment
	}
	return writeTimeslip(c, http.MethodPost, "/timeslips", fields)
}

// Update updates a time entry and returns the saved timeslip.
func Update(c *freeagent.Client, id string, opts UpdateOptions) (Timeslip, error) {
	endpoint, err := timeslipEndpoint(id)
	if err != nil {
		return Timeslip{}, err
	}

	fields := map[string]string{}
	if opts.UserID != nil {
		fields["user"] = freeagent.BaseURL + "/users/" + *opts.UserID
	}
	if opts.ProjectID != nil {
		fields["project"] = freeagent.BaseURL + "/projects/" + *opts.ProjectID
	}
	if opts.TaskID != nil {
		fields["task"] = freeagent.BaseURL + "/tasks/" + *opts.TaskID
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
	return writeTimeslip(c, http.MethodPut, endpoint, fields)
}

// Delete deletes a time entry without prompting for confirmation.
func Delete(c *freeagent.Client, id string) error {
	endpoint, err := timeslipEndpoint(id)
	if err != nil {
		return err
	}
	return c.APIRequest(http.MethodDelete, endpoint, nil, nil)
}

func timeslipEndpoint(id string) (string, error) {
	// TODO: Move ID validation to internal/validate.
	// Currently accepts zero and negative IDs.
	if _, err := strconv.Atoi(id); err != nil {
		return "", fmt.Errorf("invalid timeslip ID %q: must be numeric", id)
	}
	return "/timeslips/" + id, nil
}

func writeTimeslip(c *freeagent.Client, method, endpoint string, fields map[string]string) (Timeslip, error) {
	payload := map[string]map[string]string{"timeslip": fields}
	var result struct {
		Timeslip Timeslip `json:"timeslip"`
	}
	if err := c.APIRequest(method, endpoint, payload, &result); err != nil {
		return Timeslip{}, err
	}
	return result.Timeslip, nil
}

package freeagent

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// ListTimeslips returns time entries matching opts. Pass ListTimeslipsOptions{} to use the
// default view with no additional filters.
func (c *Client) ListTimeslips(opts ListTimeslipsOptions) ([]Timeslip, error) {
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
		query.Set("user", BaseURL+"/users/"+opts.UserID)
	}
	if opts.ProjectID != "" {
		query.Set("project", BaseURL+"/projects/"+opts.ProjectID)
	}
	if opts.TaskID != "" {
		query.Set("task", BaseURL+"/tasks/"+opts.TaskID)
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
	return Paginate[Timeslip](c, endpoint, "timeslips")
}

// Timeslip records time spent on a task. DatedOn is a calendar date and Hours is a decimal
// string. InvoiceURL is empty when the entry has no associated invoice.
type Timeslip struct {
	URL        string `json:"url"`
	UserURL    string `json:"user"`
	ProjectURL string `json:"project"`
	TaskURL    string `json:"task"`
	DatedOn    string `json:"dated_on"`
	Hours      string `json:"hours"`
	Comment    string `json:"comment"`
	InvoiceURL string `json:"billed_on_invoice"`
}

// ListTimeslipsOptions filters time entries by view, resource IDs, and dates. Empty fields
// are omitted from the request.
type ListTimeslipsOptions struct {
	// View selects "all", "unbilled", or "running".
	View string
	// UserID is the numeric ID of the user who recorded the time.
	UserID string
	// ProjectID is the numeric ID of the project.
	ProjectID string
	// TaskID is the numeric ID of the task.
	TaskID string
	// FromDate is the start date in YYYY-MM-DD format.
	FromDate string
	// ToDate is the end date in YYYY-MM-DD format.
	ToDate string
}

// CreateTimeslipOptions describes a new time entry. DatedOn uses YYYY-MM-DD,
// and Hours is a decimal string such as "1.5".
type CreateTimeslipOptions struct {
	UserID    string
	ProjectID string
	TaskID    string
	DatedOn   string
	Hours     string
	Comment   string
}

// CreateTimeslip creates a time entry and returns the saved timeslip.
func (c *Client) CreateTimeslip(opts CreateTimeslipOptions) (Timeslip, error) {
	fields := map[string]string{
		"user":     BaseURL + "/users/" + opts.UserID,
		"project":  BaseURL + "/projects/" + opts.ProjectID,
		"task":     BaseURL + "/tasks/" + opts.TaskID,
		"dated_on": opts.DatedOn,
		"hours":    opts.Hours,
	}
	if opts.Comment != "" {
		fields["comment"] = opts.Comment
	}
	return c.writeTimeslip(http.MethodPost, "/timeslips", fields)
}

// UpdateTimeslipOptions specifies which fields to change. A nil field leaves it
// unchanged. To clear a comment, set Comment to a pointer to an empty string.
type UpdateTimeslipOptions struct {
	UserID    *string
	ProjectID *string
	TaskID    *string
	DatedOn   *string
	Hours     *string
	Comment   *string
}

// UpdateTimeslip updates a time entry and returns the saved timeslip.
func (c *Client) UpdateTimeslip(id string, opts UpdateTimeslipOptions) (Timeslip, error) {
	endpoint, err := timeslipEndpoint(id)
	if err != nil {
		return Timeslip{}, err
	}

	fields := map[string]string{}
	if opts.UserID != nil {
		fields["user"] = BaseURL + "/users/" + *opts.UserID
	}
	if opts.ProjectID != nil {
		fields["project"] = BaseURL + "/projects/" + *opts.ProjectID
	}
	if opts.TaskID != nil {
		fields["task"] = BaseURL + "/tasks/" + *opts.TaskID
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
	return c.writeTimeslip(http.MethodPut, endpoint, fields)
}

// DeleteTimeslip deletes a time entry without prompting for confirmation.
func (c *Client) DeleteTimeslip(id string) error {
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

func (c *Client) writeTimeslip(method, endpoint string, fields map[string]string) (Timeslip, error) {
	payload := map[string]map[string]string{"timeslip": fields}
	var result struct {
		Timeslip Timeslip `json:"timeslip"`
	}
	if err := c.APIRequest(method, endpoint, payload, &result); err != nil {
		return Timeslip{}, err
	}
	return result.Timeslip, nil
}

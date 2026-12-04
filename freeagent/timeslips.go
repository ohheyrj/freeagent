package freeagent

import (
	"fmt"
	"net/url"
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

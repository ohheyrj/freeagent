package freeagent

import (
	"fmt"
	"net/url"
)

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

type ListTimeslipsOptions struct {
	View      string
	UserID    string
	ProjectID string
	TaskID    string
	FromDate  string
	ToDate    string
}

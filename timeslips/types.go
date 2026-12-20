package timeslips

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

// ListOptions filters time entries by view, resource IDs, and dates. Empty fields
// are omitted from the request. Supplied IDs must be positive integers.
type ListOptions struct {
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

// CreateOptions describes a new time entry. UserID, ProjectID, and TaskID
// are required and must be positive integers. DatedOn uses YYYY-MM-DD,
// and Hours is a decimal string such as "1.5".
type CreateOptions struct {
	UserID    string
	ProjectID string
	TaskID    string
	DatedOn   string
	Hours     string
	Comment   string
}

// UpdateOptions specifies which fields to change. A nil field leaves it
// unchanged. Supplied IDs must be positive integers, not empty strings.
// To clear a comment, set Comment to a pointer to an empty string.
type UpdateOptions struct {
	UserID    *string
	ProjectID *string
	TaskID    *string
	DatedOn   *string
	Hours     *string
	Comment   *string
}

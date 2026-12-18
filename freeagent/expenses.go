package freeagent

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// ListExpenses returns expenses matching opts with automatic pagination.
// Pass ListExpensesOptions{} to use FreeAgent's default view with no
// additional filters.
func (c *Client) ListExpenses(opts ListExpensesOptions) ([]ExpenseItem, error) {
	query := url.Values{}
	switch opts.View {
	case "":
		// Use FreeAgent's default view.
	case "recent", "recurring":
		query.Set("view", opts.View)
	default:
		return nil, fmt.Errorf("invalid view %q (must be recent or recurring)", opts.View)
	}

	if opts.ProjectID != "" {
		query.Set("project", BaseURL+"/projects/"+opts.ProjectID)
	}
	if opts.FromDate != "" {
		query.Set("from_date", opts.FromDate)
	}
	if opts.ToDate != "" {
		query.Set("to_date", opts.ToDate)
	}
	if opts.UpdatedSince != "" {
		query.Set("updated_since", opts.UpdatedSince)
	}

	endpoint := "/expenses"
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}
	return Paginate[ExpenseItem](c, endpoint, "expenses")
}

// GetExpense fetches a single expense by its internal numeric ID,
// not its resource URL.
func (c *Client) GetExpense(expenseID string) (ExpenseItem, error) {
	// TODO: Move ID validation to internal/validate.
	n, err := strconv.ParseUint(expenseID, 10, 64)
	if err != nil || n == 0 {
		return ExpenseItem{}, fmt.Errorf(
			"invalid expense ID %q: must be a positive integer", expenseID,
		)
	}

	endpoint := "/expenses/" + expenseID
	var result struct {
		Expense ExpenseItem `json:"expense"`
	}

	if err := c.APIRequest(http.MethodGet, endpoint, nil, &result); err != nil {
		return ExpenseItem{}, fmt.Errorf(
			"get expense: %w", err,
		)
	}
	return result.Expense, nil
}

const maxExpenseAttachmentSize = 5_000_000 // 5 MB before base64 encoding

func validateExpenseAttachment(attachment *ExpenseAttachment, fileURL string) error {
	if attachment == nil {
		return nil
	}
	if fileURL != "" {
		return fmt.Errorf("attachment and file cannot both be provided")
	}
	if len(attachment.Data) == 0 {
		return fmt.Errorf("expense attachment data is required")
	}
	if len(attachment.Data) > maxExpenseAttachmentSize {
		return fmt.Errorf("expense attachment exceeds the 5 MB limit")
	}
	if attachment.FileName == "" {
		return fmt.Errorf("expense attachment filename is required")
	}
	switch attachment.ContentType {
	case "image/png", "image/x-png", "image/jpeg", "image/jpg", "image/gif", "application/x-pdf":
		return nil
	default:
		return fmt.Errorf("unsupported expense attachment content type %q", attachment.ContentType)
	}
}

// CreateExpense creates an expense and returns the created resource.
// It validates any attachment before sending the request.
// If the response body omits the expense URL, it uses the Location
// header when present.
func (c *Client) CreateExpense(opts CreateExpenseOptions) (ExpenseItem, error) {
	if err := validateExpenseAttachment(opts.Attachment, opts.FileURL); err != nil {
		return ExpenseItem{}, err
	}

	payload := struct {
		Expense CreateExpenseOptions `json:"expense"`
	}{Expense: opts}
	endpoint := "/expenses"

	var result struct {
		Expense ExpenseItem `json:"expense"`
	}
	resp, body, err := c.DoRequest(http.MethodPost, endpoint, payload)
	if err != nil {
		return ExpenseItem{}, err
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return ExpenseItem{}, fmt.Errorf("decode created expense: %w", err)
	}
	if result.Expense.ExpenseURL == "" {
		result.Expense.ExpenseURL = resp.Header.Get("Location")
	}
	return result.Expense, nil
}

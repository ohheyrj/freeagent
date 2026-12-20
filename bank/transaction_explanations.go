package bank

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/ohheyrj/freeagent"
	"github.com/ohheyrj/freeagent/internal/validate"
)

// ListTransactionExplanations fetches explanations with automatic
// pagination. Pass the internal bank account ID, not its URL or account number.
func ListTransactionExplanations(ctx context.Context, c *freeagent.Client, accountID string) ([]TransactionExplanation, error) {
	q := url.Values{}
	q.Set("bank_account", c.ResourceURL("/bank_accounts/"+accountID))
	return freeagent.Paginate[TransactionExplanation](ctx, c, "/bank_transaction_explanations?"+q.Encode(), "bank_transaction_explanations")
}

// ListTransactionExplanationAttachments returns attachment metadata, not
// file contents. Pass the internal explanation ID, not the bank transaction ID.
func ListTransactionExplanationAttachments(ctx context.Context, c *freeagent.Client, explanationID string) ([]TransactionExplanationAttachment, error) {
	endpoint := "/bank_transaction_explanations/" + explanationID + "/attachments"
	var result struct {
		Attachments []TransactionExplanationAttachment `json:"attachments"`
	}
	if err := c.APIRequest(ctx, http.MethodGet, endpoint, nil, &result); err != nil {
		return nil, err
	}
	return result.Attachments, nil
}

// CreateTransactionExplanation creates an explanation for an existing bank
// transaction. If the response body omits the explanation URL, it uses the
// Location header when present. This function sends a POST; it does not preview
// the request or look up category codes.
func CreateTransactionExplanation(ctx context.Context, c *freeagent.Client, opts CreateTransactionExplanationOptions) (TransactionExplanation, error) {
	payload := struct {
		Explanation CreateTransactionExplanationOptions `json:"bank_transaction_explanation"`
	}{Explanation: opts}
	endpoint := "/bank_transaction_explanations"

	var result struct {
		Explanation TransactionExplanation `json:"bank_transaction_explanation"`
	}
	resp, body, err := c.DoRequest(ctx, http.MethodPost, endpoint, payload)
	if err != nil {
		return TransactionExplanation{}, err
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return TransactionExplanation{}, fmt.Errorf("decode created explanation: %w", err)
	}
	if result.Explanation.URL == "" {
		result.Explanation.URL = resp.Header.Get("Location")
	}
	return result.Explanation, nil
}

// ApproveTransactionExplanation clears the review flag on an explanation.
// Pass the internal explanation ID, not the bank transaction ID or a URL.
func ApproveTransactionExplanation(ctx context.Context, c *freeagent.Client, explanationID string) error {
	if err := validate.ID("explanation", explanationID); err != nil {
		return err
	}

	payload := map[string]map[string]bool{
		"bank_transaction_explanation": {"marked_for_review": false},
	}
	endpoint := "/bank_transaction_explanations/" + explanationID
	if err := c.APIRequest(ctx, http.MethodPut, endpoint, payload, nil); err != nil {
		return fmt.Errorf("approve bank transaction explanation: %w", err)
	}
	return nil
}

// CreateTransactionExplanationAttachment uploads one file to the explanation
// identified by its internal numeric ID and returns the full attachment list.
func CreateTransactionExplanationAttachment(ctx context.Context, c *freeagent.Client,
	explanationID string, opts CreateTransactionExplanationAttachmentOptions,
) ([]TransactionExplanationAttachment, error) {
	if err := validate.ID("explanation", explanationID); err != nil {
		return nil, err
	}
	endpoint := "/bank_transaction_explanations/" + explanationID + "/attachments"
	payload := struct {
		Attachments []CreateTransactionExplanationAttachmentOptions `json:"attachments"`
	}{
		Attachments: []CreateTransactionExplanationAttachmentOptions{opts},
	}

	var result struct {
		Attachments []TransactionExplanationAttachment `json:"attachments"`
	}
	if err := c.APIRequest(ctx, http.MethodPost, endpoint, payload, &result); err != nil {
		return nil, err
	}
	return result.Attachments, nil
}

// DeleteTransactionExplanationAttachment removes one file from an explanation
// without removing its other attachments. Pass the internal numeric explanation
// ID and attachment ID, not their resource URLs.
func DeleteTransactionExplanationAttachment(ctx context.Context, c *freeagent.Client, explanationID, attachmentID string) error {
	if err := validate.ID("explanation", explanationID); err != nil {
		return err
	}

	if err := validate.ID("attachment", attachmentID); err != nil {
		return err
	}

	payload := map[string][]map[string]string{
		"attachments": {
			{
				"url":      c.ResourceURL("/attachments/" + attachmentID),
				"_destroy": "true",
			},
		},
	}

	endpoint := "/bank_transaction_explanations/" + explanationID + "/attachments"
	if err := c.APIRequest(ctx, http.MethodPut, endpoint, payload, nil); err != nil {
		return fmt.Errorf("delete bank transaction explanation attachment: %w", err)
	}
	return nil
}

// UpdateTransactionExplanation updates the selected fields on an explanation.
// Pass the internal explanation ID, not the bank transaction ID.
func UpdateTransactionExplanation(ctx context.Context, c *freeagent.Client, explanationID string, opts UpdateTransactionExplanationOptions) error {
	if err := validate.ID("explanation", explanationID); err != nil {
		return err
	}
	if opts.CategoryURL == nil && opts.Description == nil {
		return fmt.Errorf("at least one explanation field must be provided")
	}

	payload := struct {
		Explanation UpdateTransactionExplanationOptions `json:"bank_transaction_explanation"`
	}{Explanation: opts}

	endpoint := "/bank_transaction_explanations/" + explanationID
	if err := c.APIRequest(ctx, http.MethodPut, endpoint, payload, nil); err != nil {
		return fmt.Errorf("update bank transaction explanation: %w", err)
	}
	return nil
}

// DeleteTransactionExplanation removes an explanation without deleting the
// underlying bank transaction. Pass the internal numeric explanation ID.
func DeleteTransactionExplanation(ctx context.Context, c *freeagent.Client, explanationID string) error {
	if err := validate.ID("explanation", explanationID); err != nil {
		return err
	}

	endpoint := "/bank_transaction_explanations/" + explanationID
	if err := c.APIRequest(ctx, http.MethodDelete, endpoint, nil, nil); err != nil {
		return fmt.Errorf("delete bank transaction explanation: %w", err)
	}
	return nil
}

// GetTransactionExplanation fetches a single explanation by its
// internal numeric ID, not the bank transaction ID or a URL.
func GetTransactionExplanation(ctx context.Context, c *freeagent.Client, explanationID string) (TransactionExplanation, error) {
	if err := validate.ID("explanation", explanationID); err != nil {
		return TransactionExplanation{}, err
	}

	endpoint := "/bank_transaction_explanations/" + explanationID
	var result struct {
		Explanation TransactionExplanation `json:"bank_transaction_explanation"`
	}

	if err := c.APIRequest(ctx, http.MethodGet, endpoint, nil, &result); err != nil {
		return TransactionExplanation{}, fmt.Errorf(
			"get bank transaction explanation: %w", err,
		)
	}
	return result.Explanation, nil
}

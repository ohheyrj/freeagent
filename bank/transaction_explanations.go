package bank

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

// ListTransactionExplanations fetches explanations with automatic
// pagination. Pass the internal bank account ID, not its URL or account number.
func ListTransactionExplanations(ctx context.Context, c *freeagent.Client, accountID string) ([]TransactionExplanation, error) {
	if err := validate.ID("bank account", accountID); err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("bank_account", c.ResourceURL(endpoint.BankAccounts+"/"+accountID))
	return freeagent.Paginate[TransactionExplanation](ctx, c, endpoint.BankTransactionExplanations+"?"+q.Encode(), "bank_transaction_explanations")
}

// ListTransactionExplanationAttachments returns attachment metadata, not
// file contents. Pass the internal explanation ID, not the bank transaction ID.
func ListTransactionExplanationAttachments(ctx context.Context, c *freeagent.Client, explanationID string) ([]TransactionExplanationAttachment, error) {
	if err := validate.ID("explanation", explanationID); err != nil {
		return nil, err
	}
	path := endpoint.BankTransactionExplanations + "/" + explanationID + "/attachments"
	return response.Get[[]TransactionExplanationAttachment](ctx, c, path, "attachments")
}

// CreateTransactionExplanation creates an explanation for an existing bank
// transaction. If the response body omits the explanation URL, it uses the
// Location header when present. This function sends a POST; it does not preview
// the request or look up category codes.
// An empty response with a Location header returns only the resource URL.
func CreateTransactionExplanation(ctx context.Context, c *freeagent.Client, opts CreateTransactionExplanationOptions) (TransactionExplanation, error) {
	payload := struct {
		Explanation CreateTransactionExplanationOptions `json:"bank_transaction_explanation"`
	}{Explanation: opts}
	return create.Post[TransactionExplanation](ctx, c, endpoint.BankTransactionExplanations, "bank_transaction_explanation", payload)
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
	path := endpoint.BankTransactionExplanations + "/" + explanationID
	if err := c.APIRequest(ctx, http.MethodPut, path, payload, nil); err != nil {
		return fmt.Errorf("approve bank transaction explanation: %w", err)
	}
	return nil
}

// CreateTransactionExplanationAttachment uploads one file to the explanation
// identified by its internal numeric ID and returns the full attachment list.
// If the list is missing, check FreeAgent before retrying the upload.
func CreateTransactionExplanationAttachment(ctx context.Context, c *freeagent.Client,
	explanationID string, opts CreateTransactionExplanationAttachmentOptions,
) ([]TransactionExplanationAttachment, error) {
	if err := validate.ID("explanation", explanationID); err != nil {
		return nil, err
	}
	path := endpoint.BankTransactionExplanations + "/" + explanationID + "/attachments"
	payload := struct {
		Attachments []CreateTransactionExplanationAttachmentOptions `json:"attachments"`
	}{
		Attachments: []CreateTransactionExplanationAttachmentOptions{opts},
	}

	var result struct {
		Attachments []TransactionExplanationAttachment `json:"attachments"`
	}
	if err := c.APIRequest(ctx, http.MethodPost, path, payload, &result); err != nil {
		return nil, err
	}
	if result.Attachments == nil {
		return nil, fmt.Errorf("missing attachments in creation response; check FreeAgent before retrying")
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
				"url":      c.ResourceURL(endpoint.Attachments + "/" + attachmentID),
				"_destroy": "true",
			},
		},
	}

	path := endpoint.BankTransactionExplanations + "/" + explanationID + "/attachments"
	if err := c.APIRequest(ctx, http.MethodPut, path, payload, nil); err != nil {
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

	path := endpoint.BankTransactionExplanations + "/" + explanationID
	if err := c.APIRequest(ctx, http.MethodPut, path, payload, nil); err != nil {
		return fmt.Errorf("update bank transaction explanation: %w", err)
	}
	return nil
}

// DeleteTransactionExplanation removes an explanation without deleting the
// underlying bank transaction. Pass the internal numeric explanation ID.
func DeleteTransactionExplanation(ctx context.Context, c *freeagent.Client, explanationID string) error {
	return resource.Delete(ctx, c, "bank transaction explanation", endpoint.BankTransactionExplanations, explanationID)
}

// GetTransactionExplanation fetches a single explanation by its
// internal numeric ID, not the bank transaction ID or a URL.
func GetTransactionExplanation(ctx context.Context, c *freeagent.Client, explanationID string) (TransactionExplanation, error) {
	if err := validate.ID("explanation", explanationID); err != nil {
		return TransactionExplanation{}, err
	}

	path := endpoint.BankTransactionExplanations + "/" + explanationID

	result, err := response.Get[TransactionExplanation](ctx, c, path, "bank_transaction_explanation")
	if err != nil {
		return TransactionExplanation{}, fmt.Errorf(
			"get bank transaction explanation: %w", err,
		)
	}
	return result, nil
}

// DeleteAllTransactionExplanationAttachments removes all files from an explanation
// without deleting the explanation. To remove just one file, use [DeleteTransactionExplanationAttachment].
func DeleteAllTransactionExplanationAttachments(ctx context.Context, c *freeagent.Client, explanationID string) error {
	if err := validate.ID("explanation", explanationID); err != nil {
		return err
	}
	path := endpoint.BankTransactionExplanations + "/" + explanationID + "/attachments"
	if err := c.APIRequest(ctx, http.MethodDelete, path, nil, nil); err != nil {
		return fmt.Errorf("delete all bank transaction explanation attachments: %w", err)
	}
	return nil
}

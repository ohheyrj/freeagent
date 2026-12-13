package freeagent

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// BankTransactionExplanation describes how a bank transaction was accounted for.
type BankTransactionExplanation struct {
	URL                string `json:"url"`
	BankTransactionURL string `json:"bank_transaction"`
	CategoryURL        string `json:"category"`
	MarkedForReview    bool   `json:"marked_for_review"`
	DatedOn            string `json:"dated_on"`
	Description        string `json:"description"`
	GrossValue         string `json:"gross_value"`
	Attachment         *struct {
		URL string `json:"url"`
	} `json:"attachment"`
	Attachments []struct {
		URL string `json:"url"`
	} `json:"attachments,omitempty"`
}

// HasAttachment reports whether the explanation includes a nonempty attachment URL
// in either the attachment list or the legacy singular field.
func (e BankTransactionExplanation) HasAttachment() bool {
	if e.Attachment != nil && e.Attachment.URL != "" {
		return true
	}
	for _, attachment := range e.Attachments {
		if attachment.URL != "" {
			return true
		}
	}
	return false
}

// ListBankTransactionExplanations fetches explanations with automatic
// pagination. Pass the internal bank account ID, not its URL or account number.
func (c *Client) ListBankTransactionExplanations(accountID string) ([]BankTransactionExplanation, error) {
	q := url.Values{}
	q.Set("bank_account", BaseURL+"/bank_accounts/"+accountID)
	return Paginate[BankTransactionExplanation](c, "/bank_transaction_explanations?"+q.Encode(), "bank_transaction_explanations")
}

// BankTransactionExplanationAttachment describes a file attached to an
// explanation. FileSize is measured in bytes; URL identifies the attachment
// resource, not the file contents.
type BankTransactionExplanationAttachment struct {
	URL         string `json:"url"`
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	Description string `json:"description"`
	FileSize    int    `json:"file_size"`
}

// CreateBankTransactionExplanationOptions supplies the fields for categorizing
// an existing bank transaction. Use full resource URLs for the transaction and
// category, a YYYY-MM-DD date, and a signed decimal string for GrossValue in
// the bank account's currency. Outgoing payments have a negative GrossValue.
type CreateBankTransactionExplanationOptions struct {
	BankTransactionURL string `json:"bank_transaction"`
	CategoryURL        string `json:"category"`
	DatedOn            string `json:"dated_on"`
	GrossValue         string `json:"gross_value"`
	Description        string `json:"description"`
}

// ListBankTransactionExplanationAttachments returns attachment metadata, not
// file contents. Pass the internal explanation ID, not the bank transaction ID.
func (c *Client) ListBankTransactionExplanationAttachments(explanationId string) ([]BankTransactionExplanationAttachment, error) {
	endpoint := "/bank_transaction_explanations/" + explanationId + "/attachments"
	var result struct {
		Attachments []BankTransactionExplanationAttachment `json:"attachments"`
	}
	if err := c.APIRequest(http.MethodGet, endpoint, nil, &result); err != nil {
		return nil, err
	}
	return result.Attachments, nil
}

// CreateBankTransactionExplanation creates an explanation for an existing bank
// transaction. If the response body omits the explanation URL, it uses the
// Location header when present. This method sends a POST; it does not preview
// the request or look up category codes.
func (c *Client) CreateBankTransactionExplanation(opts CreateBankTransactionExplanationOptions) (BankTransactionExplanation, error) {
	payload := struct {
		Explanation CreateBankTransactionExplanationOptions `json:"bank_transaction_explanation"`
	}{Explanation: opts}
	endpoint := "/bank_transaction_explanations"

	var result struct {
		Explanation BankTransactionExplanation `json:"bank_transaction_explanation"`
	}
	resp, body, err := c.DoRequest(http.MethodPost, endpoint, payload)
	if err != nil {
		return BankTransactionExplanation{}, err
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return BankTransactionExplanation{}, fmt.Errorf("decode created explanation: %w", err)
	}
	if result.Explanation.URL == "" {
		result.Explanation.URL = resp.Header.Get("Location")
	}
	return result.Explanation, nil
}

// ApproveBankTransactionExplanation clears the review flag on an explanation.
// Pass the internal explanation ID, not the bank transaction ID or a URL.
func (c *Client) ApproveBankTransactionExplanation(explanationID string) error {
	n, err := strconv.ParseUint(explanationID, 10, 64)
	if err != nil || n == 0 {
		return fmt.Errorf("invalid explanation ID %q: must be a positive integer", explanationID)
	}

	payload := map[string]map[string]bool{
		"bank_transaction_explanation": {"marked_for_review": false},
	}
	endpoint := "/bank_transaction_explanations/" + explanationID
	if err := c.APIRequest(http.MethodPut, endpoint, payload, nil); err != nil {
		return fmt.Errorf("approve bank transaction explanation: %w", err)
	}
	return nil
}

// CreateBankTransactionExplanationAttachmentOptions describes one file to
// upload. Data holds raw file bytes, which are encoded as base64 in JSON.
type CreateBankTransactionExplanationAttachmentOptions struct {
	Data        []byte `json:"data"`
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	Description string `json:"description,omitempty"`
}

// CreateBankTransactionExplanationAttachment uploads one file to the explanation
// identified by its internal numeric ID and returns the full attachment list.
func (c *Client) CreateBankTransactionExplanationAttachment(
	explanationId string, opts CreateBankTransactionExplanationAttachmentOptions,
) ([]BankTransactionExplanationAttachment, error) {
	n, err := strconv.ParseUint(explanationId, 10, 64)
	if err != nil || n == 0 {
		return nil, fmt.Errorf("invalid explanation ID %q: must be a positive integer", explanationId)
	}
	endpoint := "/bank_transaction_explanations/" + explanationId + "/attachments"
	payload := struct {
		Attachments []CreateBankTransactionExplanationAttachmentOptions `json:"attachments"`
	}{
		Attachments: []CreateBankTransactionExplanationAttachmentOptions{opts},
	}

	var result struct {
		Attachments []BankTransactionExplanationAttachment `json:"attachments"`
	}
	if err := c.APIRequest(http.MethodPost, endpoint, payload, &result); err != nil {
		return nil, err
	}
	return result.Attachments, nil
}

// DeleteBankTransactionExplanationAttachment removes one file from an explanation
// without removing its other attachments. Pass the internal numeric explanation
// ID and attachment ID, not their resource URLs.
func (c *Client) DeleteBankTransactionExplanationAttachment(explanationID, attachmentID string) error {
	n, err := strconv.ParseUint(explanationID, 10, 64)
	if err != nil || n == 0 {
		return fmt.Errorf("invalid explanation ID %q: must be a positive integer", explanationID)
	}

	n, err = strconv.ParseUint(attachmentID, 10, 64)
	if err != nil || n == 0 {
		return fmt.Errorf("invalid attachment ID %q: must be a positive integer", attachmentID)
	}

	payload := map[string][]map[string]string{
		"attachments": {
			{
				"url":      BaseURL + "/attachments/" + attachmentID,
				"_destroy": "true",
			},
		},
	}

	endpoint := "/bank_transaction_explanations/" + explanationID + "/attachments"
	if err := c.APIRequest(http.MethodPut, endpoint, payload, nil); err != nil {
		return fmt.Errorf("delete bank transaction explanation attachment: %w", err)
	}
	return nil
}

// UpdateBankTransactionExplanationOptions describes which fields to update.
// A nil field leaves the existing value unchanged.
type UpdateBankTransactionExplanationOptions struct {
	// CategoryURL is the full FreeAgent category resource URL.
	CategoryURL *string `json:"category,omitempty"`
	Description *string `json:"description,omitempty"`
}

// UpdateBankTransactionExplanation updates the selected fields on an explanation.
// Pass the internal explanation ID, not the bank transaction ID.
func (c *Client) UpdateBankTransactionExplanation(explanationID string, opts UpdateBankTransactionExplanationOptions) error {
	n, err := strconv.ParseUint(explanationID, 10, 64)
	if err != nil || n == 0 {
		return fmt.Errorf("invalid explanation ID %q: must be a positive integer", explanationID)
	}
	if opts.CategoryURL == nil && opts.Description == nil {
		return fmt.Errorf("at least one explanation field must be provided")
	}

	payload := struct {
		Explanation UpdateBankTransactionExplanationOptions `json:"bank_transaction_explanation"`
	}{Explanation: opts}

	endpoint := "/bank_transaction_explanations/" + explanationID
	if err := c.APIRequest(http.MethodPut, endpoint, payload, nil); err != nil {
		return fmt.Errorf("update bank transaction explanation: %w", err)
	}
	return nil
}

// DeleteBankTransactionExplanation removes an explanation without deleting the
// underlying bank transaction. Pass the internal numeric explanation ID.
func (c *Client) DeleteBankTransactionExplanation(explanationID string) error {
	n, err := strconv.ParseUint(explanationID, 10, 64)
	if err != nil || n == 0 {
		return fmt.Errorf("invalid explanation ID %q: must be a positive integer", explanationID)
	}

	endpoint := "/bank_transaction_explanations/" + explanationID
	if err := c.APIRequest(http.MethodDelete, endpoint, nil, nil); err != nil {
		return fmt.Errorf("delete bank transaction explanation: %w", err)
	}
	return nil
}

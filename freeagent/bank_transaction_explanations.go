package freeagent

import (
	"net/http"
	"net/url"
)

// BankTransactionExplanation describes how a bank transaction was accounted for.
type BankTransactionExplanation struct {
	URL                string `json:"url"`
	BankTransactionURL string `json:"bank_transaction"`
	CategoryURL        string `json:"category"`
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

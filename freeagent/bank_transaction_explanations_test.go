package freeagent

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestListBankTransactionExplanations(t *testing.T) {
	calls := 0
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			endpoint, _, _ := strings.Cut(req.URL.String(), "?")
			if want := BaseURL + "/bank_transaction_explanations"; req.Method != http.MethodGet || endpoint != want {
				t.Errorf("request = %s %s, want GET %s", req.Method, endpoint, want)
			}
			if got, want := req.URL.Query().Get("bank_account"), BaseURL+"/bank_accounts/17"; got != want {
				t.Errorf("bank_account = %q, want %q", got, want)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body: io.NopCloser(strings.NewReader(`{
					"bank_transaction_explanations": [{
						"bank_transaction": "https://api.freeagent.com/v2/bank_transactions/23",
						"category": "https://api.freeagent.com/v2/categories/285"
					}]
				}`)),
			}, nil
		}),
	}}

	got, err := client.ListBankTransactionExplanations("17")
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Errorf("sent %d requests, want 1", calls)
	}
	if len(got) != 1 {
		t.Fatalf("got %d explanations, want 1", len(got))
	}
	if want := "https://api.freeagent.com/v2/bank_transactions/23"; got[0].BankTransactionURL != want {
		t.Errorf("BankTransactionURL = %q, want %q", got[0].BankTransactionURL, want)
	}
	if want := "https://api.freeagent.com/v2/categories/285"; got[0].CategoryURL != want {
		t.Errorf("CategoryURL = %q, want %q", got[0].CategoryURL, want)
	}
}

func TestListBankTransactionExplanationAttachments(t *testing.T) {
	calls := 0
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			if want := BaseURL + "/bank_transaction_explanations/31/attachments"; req.Method != http.MethodGet || req.URL.String() != want {
				t.Errorf("request = %s %s, want GET %s", req.Method, req.URL, want)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body: io.NopCloser(strings.NewReader(`{
					"attachments": [{
						"url": "https://api.freeagent.com/v2/attachments/8",
						"file_name": "receipt.pdf",
						"content_type": "application/pdf",
						"file_size": 7673,
						"description": "Receipt for printer"
					}]
				}`)),
			}, nil
		}),
	}}

	got, err := client.ListBankTransactionExplanationAttachments("31")
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Errorf("sent %d requests, want 1", calls)
	}
	want := BankTransactionExplanationAttachment{
		URL:         "https://api.freeagent.com/v2/attachments/8",
		FileName:    "receipt.pdf",
		ContentType: "application/pdf",
		FileSize:    7673,
		Description: "Receipt for printer",
	}
	if len(got) != 1 || got[0] != want {
		t.Errorf("attachments = %+v, want [%+v]", got, want)
	}
}

func TestFetchAttachmentMap(t *testing.T) {
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body: io.NopCloser(strings.NewReader(`{
					"bank_transaction_explanations": [
						{
							"bank_transaction": "https://api.freeagent.com/v2/bank_transactions/23",
							"attachment": {"url": "https://api.freeagent.com/v2/attachments/8"}
						},
						{
							"bank_transaction": "https://api.freeagent.com/v2/bank_transactions/24"
						},
						{
							"bank_transaction": "https://api.freeagent.com/v2/bank_transactions/25",
							"attachment": {"url": ""},
							"attachments": [{"url": ""}]
						},
						{
							"bank_transaction": "https://api.freeagent.com/v2/bank_transactions/26",
							"attachments": [{"url": ""}, {"url": "https://api.freeagent.com/v2/attachments/9"}]
						}
					]
				}`)),
			}, nil
		}),
	}}

	got, err := client.FetchAttachmentMap("17")
	if err != nil {
		t.Fatal(err)
	}

	const singular = "https://api.freeagent.com/v2/bank_transactions/23"
	const plural = "https://api.freeagent.com/v2/bank_transactions/26"
	if len(got) != 2 || !got[singular] || !got[plural] {
		t.Errorf("FetchAttachmentMap = %v, want only %s and %s", got, singular, plural)
	}
}

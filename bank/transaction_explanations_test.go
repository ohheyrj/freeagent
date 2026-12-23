package bank

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestListTransactionExplanations(t *testing.T) {
	calls := 0
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
			calls++
			endpoint, _, _ := strings.Cut(req.URL.String(), "?")
			if want := freeagent.DefaultBaseURL + "/bank_transaction_explanations"; req.Method != http.MethodGet || endpoint != want {
				t.Errorf("request = %s %s, want GET %s", req.Method, endpoint, want)
			}
			if got, want := req.URL.Query().Get("bank_account"), freeagent.DefaultBaseURL+"/bank_accounts/17"; got != want {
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

	got, err := ListTransactionExplanations(t.Context(), client, "17")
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

func TestGetTransactionExplanation(t *testing.T) {
	calls := 0
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
			calls++
			want := freeagent.DefaultBaseURL + "/bank_transaction_explanations/42"
			if req.Method != http.MethodGet || req.URL.String() != want {
				t.Errorf("request = %s %s, want GET %s", req.Method, req.URL, want)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body: io.NopCloser(strings.NewReader(`{
					"bank_transaction_explanation": {
						"bank_transaction": "https://api.freeagent.com/v2/bank_transactions/8",
						"gross_value": "-730.0",
						"sales_tax_value": "-121.67",
						"is_deletable": true,
						"attachments": [{"url": "https://api.freeagent.com/v2/attachments/3"}]
					}
				}`)),
			}, nil
		}),
	}}

	got, err := GetTransactionExplanation(t.Context(), client, "42")
	if err != nil {
		t.Fatal(err)
	}
	if got.BankTransactionURL != freeagent.DefaultBaseURL+"/bank_transactions/8" || got.GrossValue != "-730.0" ||
		got.SalesTaxValue != "-121.67" || !got.IsDeletable {
		t.Errorf("unexpected explanation: %+v", got)
	}
	if len(got.Attachments) != 1 || got.Attachments[0].URL != freeagent.DefaultBaseURL+"/attachments/3" {
		t.Errorf("unexpected attachments: %+v", got.Attachments)
	}
	if calls != 1 {
		t.Errorf("sent %d requests, want 1", calls)
	}
}

func TestGetTransactionExplanationRejectsInvalidID(t *testing.T) {
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
			t.Fatalf("invalid ID triggered an HTTP request: %s", req.URL)
			return nil, nil
		}),
	}}

	for _, id := range []string{"", "0", "-1", "abc", "17/attachments"} {
		if _, err := GetTransactionExplanation(t.Context(), client, id); err == nil {
			t.Errorf("GetTransactionExplanation(%q) returned no error", id)
		}
	}
}

func TestGetTransactionExplanationNotFound(t *testing.T) {
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}, nil
		}),
	}}

	_, err := GetTransactionExplanation(t.Context(), client, "17")
	if err == nil || !strings.Contains(err.Error(), "api error 404") {
		t.Fatalf("GetTransactionExplanation error = %v, want API error 404", err)
	}
}

func TestListTransactionExplanationAttachments(t *testing.T) {
	calls := 0
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
			calls++
			if want := freeagent.DefaultBaseURL + "/bank_transaction_explanations/31/attachments"; req.Method != http.MethodGet || req.URL.String() != want {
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

	got, err := ListTransactionExplanationAttachments(t.Context(), client, "31")
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Errorf("sent %d requests, want 1", calls)
	}
	want := TransactionExplanationAttachment{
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
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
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

	got, err := FetchAttachmentMap(t.Context(), client, "17")
	if err != nil {
		t.Fatal(err)
	}

	const singular = "https://api.freeagent.com/v2/bank_transactions/23"
	const plural = "https://api.freeagent.com/v2/bank_transactions/26"
	if len(got) != 2 || !got[singular] || !got[plural] {
		t.Errorf("FetchAttachmentMap = %v, want only %s and %s", got, singular, plural)
	}
}

func TestCreateTransactionExplanation(t *testing.T) {
	opts := CreateTransactionExplanationOptions{
		BankTransactionURL: freeagent.DefaultBaseURL + "/bank_transactions/23",
		CategoryURL:        freeagent.DefaultBaseURL + "/categories/285",
		DatedOn:            "2026-12-07",
		GrossValue:         "-10.80",
		Description:        "Software subscription",
	}
	wantFields := map[string]string{
		"bank_transaction": opts.BankTransactionURL,
		"category":         opts.CategoryURL,
		"dated_on":         opts.DatedOn,
		"gross_value":      opts.GrossValue,
		"description":      opts.Description,
	}

	calls := 0
	wantLocation := freeagent.DefaultBaseURL + "/bank_transaction_explanations/31"
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
			calls++
			wantURL := freeagent.DefaultBaseURL + "/bank_transaction_explanations"
			if req.Method != http.MethodPost || req.URL.String() != wantURL {
				t.Errorf("request = %s %s, want POST %s", req.Method, req.URL, wantURL)
			}

			var payload map[string]map[string]string
			if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
				t.Fatalf("decode request: %v", err)
			}
			if len(payload) != 1 || !maps.Equal(payload["bank_transaction_explanation"], wantFields) {
				t.Errorf("payload = %v, want bank_transaction_explanation with %v", payload, wantFields)
			}

			return &http.Response{
				StatusCode: http.StatusCreated,
				Header:     http.Header{"Location": {wantLocation}},
				Body: io.NopCloser(strings.NewReader(`{
					"bank_transaction_explanation": {
						"bank_transaction": "https://api.freeagent.com/v2/bank_transactions/23",
						"category": "https://api.freeagent.com/v2/categories/285"
					}
				}`)),
			}, nil
		}),
	}}

	got, err := CreateTransactionExplanation(t.Context(), client, opts)
	if err != nil {
		t.Fatal(err)
	}
	if got.URL != wantLocation {
		t.Errorf("URL = %q, want %q from Location", got.URL, wantLocation)
	}
	if calls != 1 {
		t.Errorf("sent %d requests, want 1", calls)
	}
	if got.BankTransactionURL != "https://api.freeagent.com/v2/bank_transactions/23" ||
		got.CategoryURL != "https://api.freeagent.com/v2/categories/285" {
		t.Errorf("unexpected explanation: %+v", got)
	}
}

func TestApproveTransactionExplanation(t *testing.T) {
	calls := 0
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
			calls++
			wantURL := freeagent.DefaultBaseURL + "/bank_transaction_explanations/31"
			if req.Method != http.MethodPut || req.URL.String() != wantURL {
				t.Errorf("request = %s %s, want PUT %s", req.Method, req.URL, wantURL)
			}
			if req.Body == nil {
				t.Fatal("PUT request has no body")
			}
			defer req.Body.Close()

			var payload map[string]map[string]any
			if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
				t.Fatalf("decode approval request: %v", err)
			}
			want := map[string]any{"marked_for_review": false}
			if len(payload) != 1 || !maps.Equal(payload["bank_transaction_explanation"], want) {
				t.Errorf("payload = %v, want bank_transaction_explanation with %v", payload, want)
			}
			return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
		}),
	}}

	if err := ApproveTransactionExplanation(t.Context(), client, "31"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Errorf("sent %d requests, want 1", calls)
	}
}

func TestCreateTransactionExplanationAttachment(t *testing.T) {
	calls := 0
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
			calls++
			wantURL := freeagent.DefaultBaseURL + "/bank_transaction_explanations/31/attachments"
			if req.Method != http.MethodPost || req.URL.String() != wantURL {
				t.Fatalf("request = %s %s, want POST %s", req.Method, req.URL, wantURL)
			}
			if req.Body == nil {
				t.Fatal("POST request has no body")
			}
			defer req.Body.Close()

			var payload map[string][]map[string]string
			if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
				t.Fatalf("decode upload request: %v", err)
			}
			files := payload["attachments"]
			want := map[string]string{
				"data":         "aGVsbG8=",
				"file_name":    "receipt.txt",
				"content_type": "text/plain",
			}
			if len(payload) != 1 || len(files) != 1 || !maps.Equal(files[0], want) {
				t.Errorf("payload = %v, want one attachment with %v", payload, want)
			}

			return &http.Response{
				StatusCode: http.StatusCreated,
				Body: io.NopCloser(strings.NewReader(`{"attachments":[
					{"file_name":"existing.pdf"},
					{"file_name":"receipt.txt","content_type":"text/plain","file_size":5}
				]}`)),
			}, nil
		}),
	}}

	got, err := CreateTransactionExplanationAttachment(t.Context(), client, "31",
		CreateTransactionExplanationAttachmentOptions{
			Data:        []byte("hello"),
			FileName:    "receipt.txt",
			ContentType: "text/plain",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Errorf("sent %d requests, want 1", calls)
	}
	if len(got) != 2 || got[0].FileName != "existing.pdf" ||
		got[1].FileName != "receipt.txt" || got[1].FileSize != 5 {
		t.Errorf("attachments = %+v, want the existing and newly uploaded files", got)
	}
}

func TestDeleteTransactionExplanationAttachment(t *testing.T) {
	calls := 0
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
			calls++
			wantURL := freeagent.DefaultBaseURL + "/bank_transaction_explanations/31/attachments"
			if req.Method != http.MethodPut || req.URL.String() != wantURL {
				t.Fatalf("request = %s %s, want PUT %s", req.Method, req.URL, wantURL)
			}
			if req.Body == nil {
				t.Fatal("PUT request has no body")
			}
			defer req.Body.Close()

			var payload map[string][]map[string]string
			if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
				t.Fatalf("decode delete request: %v", err)
			}
			files := payload["attachments"]
			want := map[string]string{
				"url":      freeagent.DefaultBaseURL + "/attachments/9",
				"_destroy": "true",
			}
			if len(payload) != 1 || len(files) != 1 || !maps.Equal(files[0], want) {
				t.Errorf("payload = %v, want one attachment with %v", payload, want)
			}
			return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
		}),
	}}

	if err := DeleteTransactionExplanationAttachment(t.Context(), client, "31", "9"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Errorf("sent %d requests, want 1", calls)
	}
}

func TestUpdateTransactionExplanation(t *testing.T) {
	for _, description := range []string{"Updated description", ""} {
		name := "set description"
		if description == "" {
			name = "send explicit empty description"
		}
		t.Run(name, func(t *testing.T) {
			calls := 0
			client := &freeagent.Client{HTTPClient: &http.Client{
				Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
					calls++
					wantURL := freeagent.DefaultBaseURL + "/bank_transaction_explanations/31"
					if req.Method != http.MethodPut || req.URL.String() != wantURL {
						t.Errorf("request = %s %s, want PUT %s", req.Method, req.URL, wantURL)
					}
					if req.Body == nil {
						t.Fatal("PUT request has no body")
					}
					defer req.Body.Close()

					var payload map[string]map[string]any
					if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
						t.Fatalf("decode update request: %v", err)
					}
					want := map[string]any{"description": description}
					if len(payload) != 1 || !maps.Equal(payload["bank_transaction_explanation"], want) {
						t.Errorf("payload = %v, want bank_transaction_explanation with %v", payload, want)
					}
					return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
				}),
			}}

			err := UpdateTransactionExplanation(t.Context(), client, "31", UpdateTransactionExplanationOptions{
				Description: &description,
			})
			if err != nil {
				t.Fatal(err)
			}
			if calls != 1 {
				t.Errorf("sent %d requests, want 1", calls)
			}
		})
	}
}

func TestDeleteTransactionExplanation(t *testing.T) {
	calls := 0
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
			calls++
			wantURL := freeagent.DefaultBaseURL + "/bank_transaction_explanations/31"
			if req.Method != http.MethodDelete || req.URL.String() != wantURL {
				t.Errorf("request = %s %s, want DELETE %s", req.Method, req.URL, wantURL)
			}
			if req.Body != nil {
				defer req.Body.Close()
				t.Error("DELETE request should not have a body")
			}
			return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
		}),
	}}

	if err := DeleteTransactionExplanation(t.Context(), client, "31"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Errorf("sent %d requests, want 1", calls)
	}
}

func TestInvalidExplanationInputs(t *testing.T) {
	c := testutil.NoRequests(t)
	if err := ApproveTransactionExplanation(t.Context(), c, "0"); err == nil {
		t.Error("approved invalid ID")
	}
	if _, err := CreateTransactionExplanationAttachment(t.Context(), c, "0", CreateTransactionExplanationAttachmentOptions{}); err == nil {
		t.Error("uploaded to invalid ID")
	}
	if err := DeleteTransactionExplanationAttachment(t.Context(), c, "0", "9"); err == nil {
		t.Error("accepted invalid explanation ID")
	}
	if err := DeleteTransactionExplanationAttachment(t.Context(), c, "31", "0"); err == nil {
		t.Error("accepted invalid attachment ID")
	}
	if err := UpdateTransactionExplanation(t.Context(), c, "0", UpdateTransactionExplanationOptions{Description: new(string)}); err == nil {
		t.Error("updated invalid ID")
	}
	if err := UpdateTransactionExplanation(t.Context(), c, "31", UpdateTransactionExplanationOptions{}); err == nil {
		t.Error("accepted empty update")
	}
	if err := DeleteTransactionExplanation(t.Context(), c, "0"); err == nil {
		t.Error("deleted invalid ID")
	}
}

func TestExplanationAPIErrors(t *testing.T) {
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		if r.Body != nil {
			r.Body.Close()
		}
		return &http.Response{StatusCode: http.StatusForbidden, Body: http.NoBody}, nil
	})}}
	check := func(operation string, err error) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), "403") {
			t.Errorf("%s: expected 403, got %v", operation, err)
		}
	}
	_, err := ListTransactionExplanationAttachments(t.Context(), c, "31")
	check("list attachments", err)
	_, err = CreateTransactionExplanation(t.Context(), c, CreateTransactionExplanationOptions{})
	check("create", err)
	check("approve", ApproveTransactionExplanation(t.Context(), c, "31"))
	_, err = CreateTransactionExplanationAttachment(t.Context(), c, "31", CreateTransactionExplanationAttachmentOptions{})
	check("upload", err)
	check("remove attachment", DeleteTransactionExplanationAttachment(t.Context(), c, "31", "9"))
	check("update", UpdateTransactionExplanation(t.Context(), c, "31", UpdateTransactionExplanationOptions{Description: new(string)}))
	check("delete", DeleteTransactionExplanation(t.Context(), c, "31"))
}

func TestCreateTransactionExplanationMalformedResponse(t *testing.T) {
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		r.Body.Close()
		return &http.Response{StatusCode: http.StatusCreated, Body: io.NopCloser(strings.NewReader("{"))}, nil
	})}}
	if _, err := CreateTransactionExplanation(t.Context(), c, CreateTransactionExplanationOptions{}); err == nil || !strings.Contains(err.Error(), "decode created bank_transaction_explanation") {
		t.Errorf("expected decoding error, got %v", err)
	}
}

func TestCreateAttachmentRequiresList(t *testing.T) {
	for _, body := range []string{"", `{}`, `{"attachments":null}`, `{"attachments":[]}`} {
		t.Run(body, func(t *testing.T) {
			calls := 0
			c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
				calls++
				r.Body.Close()
				return &http.Response{StatusCode: 201, Header: http.Header{"Location": {"/attachments/1"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}}
			got, err := CreateTransactionExplanationAttachment(t.Context(), c, "1", CreateTransactionExplanationAttachmentOptions{})
			if calls != 1 {
				t.Fatalf("calls = %d", calls)
			}
			if body == `{"attachments":[]}` {
				if err != nil || got == nil || len(got) != 0 {
					t.Fatalf("expected empty list, got %v, %v", got, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "check FreeAgent before retrying") {
				t.Fatalf("expected missing list error, got %v", err)
			}
		})
	}
}

func TestBankListRejectsInvalidIDs(t *testing.T) {
	c := testutil.NoRequests(t)
	for _, id := range []string{"", "0", "-1", "1/2"} {
		if _, err := ListTransactions(t.Context(), c, ListTransactionsOptions{AccountID: id}); err == nil {
			t.Errorf("ListTransactions accepted %q", id)
		}
		if _, err := ListTransactionExplanations(t.Context(), c, id); err == nil {
			t.Errorf("ListTransactionExplanations accepted %q", id)
		}
		if _, err := ListTransactionExplanationAttachments(t.Context(), c, id); err == nil {
			t.Errorf("ListTransactionExplanationAttachments accepted %q", id)
		}
	}
}

func TestDeleteAllTransactionExplanationAttachments(t *testing.T) {
	testutil.CheckDelete(t, DeleteAllTransactionExplanationAttachments, "explanation ID", "42", "/bank_transaction_explanations/42/attachments")
}

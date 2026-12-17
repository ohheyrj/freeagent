package freeagent

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func TestCreateInvoiceCustomItems(t *testing.T) {
	disabled := false
	opts := CreateInvoiceOptions{
		Contact: BaseURL + "/contacts/7", DatedOn: "2026-12-17",
		PaymentMethods: &InvoicePaymentMethods{Stripe: &disabled},
		InvoiceItems: []InvoiceItem{
			{Description: "Consulting", ItemType: "Services", Quantity: "1", Price: "20.00", SalesTaxRate: "0"},
			{Description: "Thanks", ItemType: "Comment"},
		},
	}
	client := &Client{HTTPClient: &http.Client{Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost || req.URL.String() != BaseURL+"/invoices" {
			t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
		}
		var got map[string]any
		if err := json.NewDecoder(req.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		want := map[string]any{"invoice": map[string]any{
			"contact": opts.Contact, "dated_on": opts.DatedOn, "payment_terms_in_days": float64(0),
			"send_new_invoice_emails": false, "include_expenses": nil, "include_estimates": nil,
			"payment_methods": map[string]any{"stripe": false},
			"invoice_items": []any{
				map[string]any{"description": "Consulting", "item_type": "Services", "quantity": "1", "price": "20.00", "sales_tax_rate": float64(0)},
				map[string]any{"description": "Thanks", "item_type": "Comment"},
			},
		}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("payload = %#v, want %#v", got, want)
		}
		return &http.Response{StatusCode: http.StatusCreated,
			Header: http.Header{"Location": {BaseURL + "/invoices/42"}},
			Body:   io.NopCloser(strings.NewReader(`{"invoice":{"status":"Draft","reference":"042"}}`)),
		}, nil
	})}}
	got, err := client.CreateInvoice(opts)
	if err != nil || got["url"] != BaseURL+"/invoices/42" || got["status"] != "Draft" || got["reference"] != "042" {
		t.Fatalf("CreateInvoice = %v, %v", got, err)
	}
}

func TestCreateInvoiceRejectsInvalidInput(t *testing.T) {
	client := &Client{HTTPClient: &http.Client{Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
		t.Fatalf("invalid input triggered request to %s", req.URL)
		return nil, nil
	})}}
	for _, tc := range []struct {
		field  string
		change func(*CreateInvoiceOptions)
	}{
		{"contact", func(o *CreateInvoiceOptions) { o.Contact = "" }},
		{"dated_on", func(o *CreateInvoiceOptions) { o.DatedOn = "2026-02-30" }},
		{"due_on", func(o *CreateInvoiceOptions) { o.DueOn = "tomorrow" }},
		{"payment terms", func(o *CreateInvoiceOptions) { o.PaymentTermsInDays = -1 }},
		{"description", func(o *CreateInvoiceOptions) { o.InvoiceItems[0].Description = " " }},
		{"price", func(o *CreateInvoiceOptions) { o.InvoiceItems[0].Price = "" }},
		{"stock_item", func(o *CreateInvoiceOptions) { o.InvoiceItems[0].ItemType = "Stock" }},
	} {
		opts := CreateInvoiceOptions{Contact: BaseURL + "/contacts/7", DatedOn: "2026-12-17",
			InvoiceItems: []InvoiceItem{{Description: "Setup", ItemType: "Services", Price: "10"}}}
		tc.change(&opts)
		if _, err := client.CreateInvoice(opts); err == nil || !strings.Contains(err.Error(), tc.field) {
			t.Errorf("expected error mentioning %s, got %v", tc.field, err)
		}
	}
}

func TestGetInvoicePDF(t *testing.T) {
	calls := 0
	client := &Client{HTTPClient: &http.Client{Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.Method != http.MethodGet || req.URL.String() != BaseURL+"/invoices/42/pdf" {
			t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"pdf":{"content":"JVBERi0x\r\nLjQKAP8="}}`)),
		}, nil
	})}}
	got, err := client.GetInvoicePDF("42")
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || string(got) != "%PDF-1.4\n\x00\xff" {
		t.Errorf("got %d requests and %q, want one request and decoded PDF bytes", calls, got)
	}
}

func TestGetInvoicePDFRejectsInvalidID(t *testing.T) {
	client := &Client{HTTPClient: &http.Client{Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
		t.Fatalf("invalid ID triggered a request to %s", req.URL)
		return nil, nil
	})}}
	for _, id := range []string{"", "0", "-1", "INV-003", "42/pdf", BaseURL + "/invoices/42"} {
		if _, err := client.GetInvoicePDF(id); err == nil {
			t.Errorf("GetInvoicePDF(%q) returned no error", id)
		}
	}
}

func TestGetInvoicePDFErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{"not found", http.StatusNotFound, "", "api error 404"},
		{"missing content", http.StatusOK, `{"pdf":{}}`, "no PDF content"},
		{"empty content", http.StatusOK, `{"pdf":{"content":""}}`, "no PDF content"},
		{"invalid base64", http.StatusOK, `{"pdf":{"content":"!invalid!"}}`, "base64"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &Client{HTTPClient: &http.Client{Transport: timeslipTransport(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})}}
			got, err := client.GetInvoicePDF("42")
			if got != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %q, %v; want nil and error containing %q", got, err, tc.want)
			}
		})
	}
}

func TestGetInvoice(t *testing.T) {
	calls := 0
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			if want := BaseURL + "/invoices/42"; req.Method != http.MethodGet || req.URL.String() != want {
				t.Errorf("request = %s %s, want GET %s", req.Method, req.URL, want)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body: io.NopCloser(strings.NewReader(
					`{"invoice":{"reference":"003","status":"Open","currency":"GBP","total_value":"200.00","invoice_items":[{"description":"Consulting","item_type":"Hours","quantity":"2.0","price":"100.00"}]}}`,
				)),
			}, nil
		}),
	}}

	got, err := client.GetInvoice("42")
	if err != nil {
		t.Fatal(err)
	}
	want := Invoice{
		Reference:  "003",
		Status:     "Open",
		Currency:   "GBP",
		TotalValue: "200.00",
		InvoiceItems: []InvoiceItem{
			{Description: "Consulting", ItemType: "Hours", Quantity: "2.0", Price: "100.00"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("invoice = %+v, want %+v", got, want)
	}

	if calls != 1 {
		t.Errorf("sent %d requests, want 1", calls)
	}
}

func TestGetInvoiceRejectsInvalidID(t *testing.T) {
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			t.Fatalf("invalid ID triggered an HTTP request: %s", req.URL)
			return nil, nil
		}),
	}}

	for _, id := range []string{"", "0", "-1", "INV-003", "17/pdf"} {
		if _, err := client.GetInvoice(id); err == nil {
			t.Errorf("GetInvoice(%q) returned no error", id)
		}
	}
}

func TestGetInvoiceNotFound(t *testing.T) {
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Body:       http.NoBody,
			}, nil
		}),
	}}

	_, err := client.GetInvoice("17")
	if err == nil || !strings.Contains(err.Error(), "api error 404") {
		t.Fatalf("GetInvoice error = %v, want API error 404", err)
	}
}

func TestListInvoicesPaginates(t *testing.T) {
	pages := []struct {
		number string
		ref    string
	}{
		{number: "1", ref: "003"},
		{number: "2", ref: "004"},
	}

	calls := 0
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			if calls >= len(pages) {
				t.Fatalf("unexpected extra request: %s", req.URL)
			}
			page := pages[calls]
			calls++

			query := req.URL.Query()
			if query.Get("page") != page.number || query.Get("view") != "overdue" {
				t.Errorf("query = %v, want page=%s and view=overdue", query, page.number)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"X-Total-Count": {"101"}},
				Body:       io.NopCloser(strings.NewReader(`{"invoices":[{"reference":"` + page.ref + `"}]}`)),
			}, nil
		}),
	}}

	got, err := client.ListInvoices(ListInvoicesOptions{View: "overdue"})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || len(got) != 2 || got[0].Reference != "003" || got[1].Reference != "004" {
		t.Fatalf("got %d requests and invoices %+v; want two pages with references 003 and 004", calls, got)
	}
}

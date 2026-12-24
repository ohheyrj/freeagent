package invoices

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestCreateCustomItems(t *testing.T) {
	disabled := false
	opts := CreateOptions{
		Contact: freeagent.DefaultBaseURL + "/contacts/7", DatedOn: "2026-12-17",
		PaymentMethods: &InvoicePaymentMethods{Stripe: &disabled},
		InvoiceItems: []InvoiceItem{
			{Description: "Consulting", ItemType: "Services", Quantity: "1", Price: "20.00", SalesTaxRate: "0"},
			{Description: "Thanks", ItemType: "Comment"},
		},
	}
	client := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost || req.URL.String() != freeagent.DefaultBaseURL+"/invoices" {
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
			Header: http.Header{"Location": {freeagent.DefaultBaseURL + "/invoices/42"}},
			Body:   io.NopCloser(strings.NewReader(`{"invoice":{"status":"Draft","reference":"042"}}`)),
		}, nil
	})}}
	got, err := Create(t.Context(), client, opts)
	if err != nil || got.URL != freeagent.DefaultBaseURL+"/invoices/42" || got.Status != "Draft" || got.Reference != "042" {
		t.Fatalf("Create = %v, %v", got, err)
	}
}

func TestCreateRejectsInvalidInput(t *testing.T) {
	client := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
		t.Fatalf("invalid input triggered request to %s", req.URL)
		return nil, nil
	})}}
	for _, tc := range []struct {
		field  string
		change func(*CreateOptions)
	}{
		{"contact", func(o *CreateOptions) { o.Contact = "" }},
		{"dated_on", func(o *CreateOptions) { o.DatedOn = "2026-02-30" }},
		{"due_on", func(o *CreateOptions) { o.DueOn = "tomorrow" }},
		{"payment terms", func(o *CreateOptions) { o.PaymentTermsInDays = -1 }},
		{"description", func(o *CreateOptions) { o.InvoiceItems[0].Description = " " }},
		{"price", func(o *CreateOptions) { o.InvoiceItems[0].Price = "" }},
		{"stock_item", func(o *CreateOptions) { o.InvoiceItems[0].ItemType = "Stock" }},
	} {
		opts := CreateOptions{Contact: freeagent.DefaultBaseURL + "/contacts/7", DatedOn: "2026-12-17",
			InvoiceItems: []InvoiceItem{{Description: "Setup", ItemType: "Services", Price: "10"}}}
		tc.change(&opts)
		if _, err := Create(t.Context(), client, opts); err == nil || !strings.Contains(err.Error(), tc.field) {
			t.Errorf("expected error mentioning %s, got %v", tc.field, err)
		}
	}
}

func TestGetPDF(t *testing.T) {
	calls := 0
	client := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.Method != http.MethodGet || req.URL.String() != freeagent.DefaultBaseURL+"/invoices/42/pdf" {
			t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"pdf":{"content":"JVBERi0x\r\nLjQKAP8="}}`)),
		}, nil
	})}}
	got, err := GetPDF(t.Context(), client, "42")
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || string(got) != "%PDF-1.4\n\x00\xff" {
		t.Errorf("got %d requests and %q, want one request and decoded PDF bytes", calls, got)
	}
}

func TestGetPDFRejectsInvalidID(t *testing.T) {
	client := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
		t.Fatalf("invalid ID triggered a request to %s", req.URL)
		return nil, nil
	})}}
	for _, id := range []string{"", "0", "-1", "INV-003", "42/pdf", freeagent.DefaultBaseURL + "/invoices/42"} {
		if _, err := GetPDF(t.Context(), client, id); err == nil {
			t.Errorf("GetPDF(%q) returned no error", id)
		}
	}
}

func TestGetPDFErrors(t *testing.T) {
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
			client := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})}}
			got, err := GetPDF(t.Context(), client, "42")
			if got != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %q, %v; want nil and error containing %q", got, err, tc.want)
			}
		})
	}
}

func TestGet(t *testing.T) {
	calls := 0
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
			calls++
			if want := freeagent.DefaultBaseURL + "/invoices/42"; req.Method != http.MethodGet || req.URL.String() != want {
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

	got, err := Get(t.Context(), client, "42")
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

func TestGetRejectsInvalidID(t *testing.T) {
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
			t.Fatalf("invalid ID triggered an HTTP request: %s", req.URL)
			return nil, nil
		}),
	}}

	for _, id := range []string{"", "0", "-1", "INV-003", "17/pdf"} {
		if _, err := Get(t.Context(), client, id); err == nil {
			t.Errorf("Get(%q) returned no error", id)
		}
	}
}

func TestGetNotFound(t *testing.T) {
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Body:       http.NoBody,
			}, nil
		}),
	}}

	_, err := Get(t.Context(), client, "17")
	if err == nil || !strings.Contains(err.Error(), "api error 404") {
		t.Fatalf("Get error = %v, want API error 404", err)
	}
}

func TestListPaginates(t *testing.T) {
	pages := []struct {
		number string
		ref    string
	}{
		{number: "1", ref: "003"},
		{number: "2", ref: "004"},
	}

	calls := 0
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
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

	got, err := List(t.Context(), client, ListOptions{View: "overdue"})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || len(got) != 2 || got[0].Reference != "003" || got[1].Reference != "004" {
		t.Fatalf("got %d requests and invoices %+v; want two pages with references 003 and 004", calls, got)
	}
}

func TestListMonthsView(t *testing.T) {
	c := testutil.MockSingleGET(t, "/invoices?page=1&per_page=100&view=last_12_months", `{"invoices":[]}`)
	if _, err := List(t.Context(), c, ListOptions{View: "last_12_months"}); err != nil {
		t.Fatal(err)
	}
	for _, view := range []string{"last_0_months", "last_-1_months", "invalid"} {
		if _, err := List(t.Context(), testutil.NoRequests(t), ListOptions{View: view}); err == nil {
			t.Errorf("accepted view %q", view)
		}
	}
}

func TestCreateResponseErrors(t *testing.T) {
	for _, tc := range []struct {
		name       string
		status     int
		body, want string
	}{
		{"rejected", 422, "invalid contact", "422"},
		{"malformed", 201, "{", "decode created invoice"},
		{"missing invoice", 201, "{}", "check FreeAgent before retrying"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
				calls++
				req.Body.Close()
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})}}
			got, err := Create(t.Context(), c, CreateOptions{Contact: freeagent.DefaultBaseURL + "/contacts/7", DatedOn: "2026-12-17"})
			if calls != 1 || got.URL != "" || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got %v, %v after %d requests; want one request and error containing %q", got, err, calls, tc.want)
			}
		})
	}
}

func TestDelete(t *testing.T) {
	testutil.CheckDelete(t, Delete, "invoice ID", "42", "/invoices/42")
}

func TestGetTimeline(t *testing.T) {
	const path = "/invoices/timeline"
	c := testutil.MockSingleGET(t, path, `{"invoice_timeline_items":[{"reference":"007","summary":"Payment","description":"Received","dated_on":"2026-01-02","amount":"14.40"}]}`)
	got, err := GetTimeline(t.Context(), c)
	want := TimelineItem{Reference: "007", Summary: "Payment", Description: "Received", DatedOn: "2026-01-02", Amount: "14.40"}
	if err != nil || len(got) != 1 || got[0] != want {
		t.Errorf("timeline: %+v, %v", got, err)
	}
	c = testutil.MockSingleGET(t, path, `{"invoice_timeline_items":[]}`)
	if items, err := GetTimeline(t.Context(), c); err != nil || len(items) != 0 {
		t.Errorf("empty timeline: %+v, %v", items, err)
	}
	testutil.CheckGETErrors(t, GetTimeline, path, "invoice_timeline_items")
}

func TestGetDefaultAdditionalText(t *testing.T) {
	const path = "/invoices/default_additional_text"
	for _, want := range []string{"Please pay within 21 days", ""} {
		c := testutil.MockSingleGET(t, path, `{"default_additional_text":"`+want+`"}`)
		if got, err := GetDefaultAdditionalText(t.Context(), c); err != nil || got != want {
			t.Errorf("got %q, %v; want %q", got, err, want)
		}
	}
	testutil.CheckGETErrors(t, GetDefaultAdditionalText, path, "default_additional_text")
}

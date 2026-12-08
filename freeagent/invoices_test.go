package freeagent

import (
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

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

package bills

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestListViews(t *testing.T) {
	for _, view := range []string{"", "all", "open", "overdue", "open_or_overdue", "open_or_overdue_payments", "open_or_overdue_refunds", "paid", "recurring", "hire_purchase", "cis"} {
		t.Run(view, func(t *testing.T) {
			endpoint := "/bills?page=1&per_page=100"
			if view != "" && view != "all" {
				endpoint += "&view=" + view
			}
			c := testutil.MockSingleGET(t, endpoint, `{"bills":[]}`)
			got, err := List(t.Context(), c, ListOptions{View: view})
			if err != nil || got == nil || len(got) != 0 {
				t.Fatalf("got %v, %v; want an empty list", got, err)
			}
		})
	}
}

func TestListPreservesFiltersAcrossPages(t *testing.T) {
	const base = "https://sandbox.example.test/v2"
	opts := ListOptions{View: "open", NestedBillItems: true, ContactID: "7", ProjectID: "2", FromDate: "2026-01-01", ToDate: "2026-01-31", UpdatedSince: "2026-01-02T09:00:00+01:00"}
	calls := 0
	transport := testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		q := url.Values{"contact": {base + "/contacts/7"}, "project": {base + "/projects/2"}, "view": {"open"}, "nested_bill_items": {"true"}, "from_date": {opts.FromDate}, "to_date": {opts.ToDate}, "updated_since": {opts.UpdatedSince}, "page": {fmt.Sprint(calls)}, "per_page": {"100"}}
		if calls > 2 || r.Method != http.MethodGet || r.URL.String() != base+"/bills?"+q.Encode() || r.Body != nil {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		body := fmt.Sprintf(`{"bills":[{"reference":"REF%d","bill_items":[{"description":"Materials","total_value":"12.00","sales_tax_rate":"20.0"}]}]}`, calls)
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"X-Total-Count": {"101"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	c, err := freeagent.NewClient(freeagent.Config{BaseURL: base, AccessToken: "test", HTTPClient: &http.Client{Transport: transport}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := List(t.Context(), c, opts)
	if err != nil || calls != 2 || len(got) != 2 || got[0].Reference != "REF1" || got[1].Reference != "REF2" {
		t.Fatalf("got %+v, %v after %d requests", got, err, calls)
	}
	if items := got[1].BillItems; len(items) != 1 || items[0].Description != "Materials" || items[0].TotalValue != "12.00" || items[0].SalesTaxRate != "20.0" {
		t.Errorf("unexpected items: %+v", items)
	}
}

func TestInvalidInputsDoNotSend(t *testing.T) {
	c := testutil.NoRequests(t)
	for _, opts := range []ListOptions{{View: "recent"}, {ContactID: "0"}, {ProjectID: "-1"}} {
		if _, err := List(t.Context(), c, opts); err == nil {
			t.Errorf("accepted %+v", opts)
		}
	}
	for _, id := range []string{"", "0", "-1", "/bills/7"} {
		if _, err := Get(t.Context(), c, id); err == nil || !strings.Contains(err.Error(), "invalid bill ID") {
			t.Errorf("Get(%q): %v", id, err)
		}
		if err := Delete(t.Context(), c, id); err == nil || !strings.Contains(err.Error(), "invalid bill ID") {
			t.Errorf("Delete(%q): %v", id, err)
		}
	}
}

func TestGet(t *testing.T) {
	c := testutil.MockSingleGET(t, "/bills/7", `{"bill":{
 "reference":"REF007","contact":"https://api.freeagent.com/v2/contacts/2",
 "total_value":"-120.00","status":"Refunded","exchange_rate":"1.00001",
 "attachment":{"file_name":"receipt.pdf","file_size":123},
 "bill_items":[{"category":"https://api.freeagent.com/v2/categories/285","total_value_ex_tax":"-100.00"}]
 }}`)
	got, err := Get(t.Context(), c, "7")
	if err != nil {
		t.Fatal(err)
	}
	if got.Reference != "REF007" || got.ContactURL != freeagent.DefaultBaseURL+"/contacts/2" || got.TotalValue != "-120.00" || got.Status != "Refunded" || got.ExchangeRate != "1.00001" {
		t.Errorf("unexpected bill: %+v", got)
	}
	if got.Attachment == nil || got.Attachment.FileName != "receipt.pdf" || got.Attachment.FileSize != 123 {
		t.Errorf("unexpected attachment: %+v", got.Attachment)
	}
	if len(got.BillItems) != 1 || got.BillItems[0].CategoryURL != freeagent.DefaultBaseURL+"/categories/285" || got.BillItems[0].TotalValueExTax != "-100.00" {
		t.Errorf("unexpected items: %+v", got.BillItems)
	}
}

func TestGetRequiresBill(t *testing.T) {
	for _, body := range []string{`{"expense":{}}`, `{"bill":null}`, `{`} {
		if _, err := Get(t.Context(), testutil.MockSingleGET(t, "/bills/7", body), "7"); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}

func TestDelete(t *testing.T) {
	calls := 0
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != http.MethodDelete || r.URL.String() != freeagent.DefaultBaseURL+"/bills/7" || r.Body != nil {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
	})}}
	if err := Delete(t.Context(), c, "7"); err != nil || calls != 1 {
		t.Fatalf("got %v after %d requests", err, calls)
	}
}

func TestBillAPIErrors(t *testing.T) {
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		if r.Body != nil {
			r.Body.Close()
		}
		return &http.Response{StatusCode: http.StatusForbidden, Body: http.NoBody}, nil
	})}}
	_, listErr := List(t.Context(), c, ListOptions{})
	_, getErr := Get(t.Context(), c, "7")
	_, createErr := Create(t.Context(), c, validBill())
	for op, err := range map[string]error{"List": listErr, "Get": getErr, "Create": createErr, "Delete": Delete(t.Context(), c, "7")} {
		var apiErr *freeagent.APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
			t.Errorf("%s: expected HTTP 403, got %v", op, err)
		}
	}
}

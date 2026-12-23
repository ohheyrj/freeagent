package invoices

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

func TestListRecurring(t *testing.T) {
	contact := "contact=" + url.QueryEscape(freeagent.DefaultBaseURL+"/contacts/42") + "&"
	const page = "page=1&per_page=100"
	for _, tc := range []struct {
		name  string
		opts  ListRecurringOptions
		query string
	}{
		{"default", ListRecurringOptions{}, page},
		{"contact", ListRecurringOptions{ContactID: "42"}, contact + page},
		{"both", ListRecurringOptions{ContactID: "42", View: "active"}, contact + page + "&view=active"},
		{"draft", ListRecurringOptions{View: "draft"}, page + "&view=draft"},
		{"inactive", ListRecurringOptions{View: "inactive"}, page + "&view=inactive"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := testutil.MockSingleGET(t, "/recurring_invoices?"+tc.query, `{"recurring_invoices":[{"reference":"002","frequency":"Weekly"}]}`)
			got, err := ListRecurring(t.Context(), c, tc.opts)
			if err != nil || len(got) != 1 || got[0].Reference != "002" || got[0].Frequency != "Weekly" {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}

func TestInvalidRecurringInputs(t *testing.T) {
	c := testutil.NoRequests(t)
	for _, opts := range []ListRecurringOptions{{View: "paid"}, {ContactID: "0"}, {ContactID: "/contacts/42"}} {
		if _, err := ListRecurring(t.Context(), c, opts); err == nil {
			t.Errorf("accepted %+v", opts)
		}
	}
	if _, err := GetRecurring(t.Context(), c, "0"); err == nil {
		t.Error("accepted zero recurring invoice ID")
	}
}

func TestGetRecurring(t *testing.T) {
	c := testutil.MockSingleGET(t, "/recurring_invoices/7", `{"recurring_invoice":{
		"url":"https://api.freeagent.com/v2/recurring_invoices/7", "reference":"002",
		"currency":"GBP", "total_value":"120.00", "frequency":"Monthly",
		"recurring_status":"Active", "next_recurs_on":"2027-01-01", "recurring_end_date":"2027-12-01"
	}}`)
	got, err := GetRecurring(t.Context(), c, "7")
	if err != nil {
		t.Fatal(err)
	}
	if got.URL != freeagent.DefaultBaseURL+"/recurring_invoices/7" || got.Reference != "002" || got.Currency != "GBP" || got.TotalValue != "120.00" {
		t.Errorf("unexpected invoice: %+v", got.Invoice)
	}
	if got.Frequency != "Monthly" || got.RecurringStatus != "Active" || got.NextRecursOn != "2027-01-01" || got.RecurringEndDate != "2027-12-01" {
		t.Errorf("unexpected schedule: %+v", got)
	}
}

func TestListRecurringPagination(t *testing.T) {
	const base = "https://sandbox.example.test/v2"
	for _, fail := range []bool{false, true} {
		t.Run(fmt.Sprintf("second page error=%t", fail), func(t *testing.T) {
			calls := 0
			transport := testutil.Transport(func(r *http.Request) (*http.Response, error) {
				calls++
				want := fmt.Sprintf("%s/recurring_invoices?contact=%s&page=%d&per_page=100&view=active", base, url.QueryEscape(base+"/contacts/42"), calls)
				if calls > 2 || r.Method != http.MethodGet || r.URL.String() != want || r.Body != nil {
					t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
				}
				if fail && calls == 2 {
					return &http.Response{StatusCode: http.StatusForbidden, Body: http.NoBody}, nil
				}
				body := fmt.Sprintf(`{"recurring_invoices":[{"reference":"REF%d"}]}`, calls)
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"X-Total-Count": {"101"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			c, err := freeagent.NewClient(freeagent.Config{BaseURL: base, AccessToken: "test", HTTPClient: &http.Client{Transport: transport}})
			if err != nil {
				t.Fatal(err)
			}
			got, err := ListRecurring(t.Context(), c, ListRecurringOptions{View: "active", ContactID: "42"})
			if calls != 2 {
				t.Fatalf("got %d requests, want 2", calls)
			}
			if fail {
				var apiErr *freeagent.APIError
				if got != nil || !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
					t.Fatalf("want no partial results and HTTP 403, got %v, %v", got, err)
				}
				return
			}
			if err != nil || len(got) != 2 || got[0].Reference != "REF1" || got[1].Reference != "REF2" {
				t.Fatalf("got %v, %v", got, err)
			}
		})
	}
}

func TestRecurringRequiresCorrectEnvelope(t *testing.T) {
	c := testutil.MockSingleGET(t, "/recurring_invoices/7", `{"invoice":{}}`)
	if _, err := GetRecurring(t.Context(), c, "7"); err == nil {
		t.Error("accepted ordinary invoice envelope")
	}
	c = testutil.MockSingleGET(t, "/recurring_invoices?page=1&per_page=100", `{"invoices":[]}`)
	if _, err := ListRecurring(t.Context(), c, ListRecurringOptions{}); err == nil {
		t.Error("accepted ordinary invoice collection")
	}
}

package freeagent

import (
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func TestListVATReturns(t *testing.T) {
	const fixture = `{"vat_returns":[{
		"url":"https://api.freeagent.com/v2/vat_returns/2023-07-31",
		"period_starts_on":"2023-05-01",
		"period_ends_on":"2023-07-31",
		"filing_due_on":"2023-09-07",
		"filing_status":"filed",
		"filed_at":"2023-10-10T10:32:49.000+00:00",
		"filed_reference":"00000000001",
		"payments":[{"label":"Payment Due","amount_due":"5450.91","due_on":"2023-09-07","status":"unpaid"}]
	},{
		"period_ends_on":"2023-10-31",
		"filing_status":"unfiled",
		"payments":[{"label":"Refund Due","amount_due":"-62.89","due_on":"2023-12-07"}]
	}]}`
	calls := 0
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			endpoint, _, _ := strings.Cut(req.URL.String(), "?")
			if want := BaseURL + "/vat_returns"; req.Method != http.MethodGet || endpoint != want {
				t.Fatalf("request = %s %s, want GET %s", req.Method, req.URL, want)
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(fixture))}, nil
		}),
	}}

	got, err := client.ListVATReturns()
	if err != nil {
		t.Fatal(err)
	}
	want := []VATReturn{
		{
			URL:            "https://api.freeagent.com/v2/vat_returns/2023-07-31",
			PeriodStartsOn: "2023-05-01",
			PeriodEndsOn:   "2023-07-31",
			FilingDueOn:    "2023-09-07",
			FilingStatus:   "filed",
			FiledAt:        "2023-10-10T10:32:49.000+00:00",
			FiledReference: "00000000001",
			Payments:       []VATReturnPayment{{Label: "Payment Due", AmountDue: "5450.91", DueOn: "2023-09-07", Status: "unpaid"}},
		},
		{
			PeriodEndsOn: "2023-10-31",
			FilingStatus: "unfiled",
			Payments:     []VATReturnPayment{{Label: "Refund Due", AmountDue: "-62.89", DueOn: "2023-12-07"}},
		},
	}
	if calls != 1 || !reflect.DeepEqual(got, want) {
		t.Errorf("made %d requests and got %+v, want 1 request and %+v", calls, got, want)
	}
}

func TestGetVATReturn(t *testing.T) {
	const fixture = `{"vat_return":{
		"period_ends_on":"2023-07-31",
		"breakdown":{
			"title":"VAT Return 01 May 23 to 31 Jul 23",
			"rows":[{"title":"VAT due on sales and other outputs","value":"9658.60","key":"vatDueSales","box_number":1}]
		}
	}}`
	calls := 0
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			if want := BaseURL + "/vat_returns/2023-07-31"; req.Method != http.MethodGet || req.URL.String() != want {
				t.Fatalf("request = %s %s, want GET %s", req.Method, req.URL, want)
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(fixture))}, nil
		}),
	}}

	got, err := client.GetVATReturn("2023-07-31")
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || got.PeriodEndsOn != "2023-07-31" {
		t.Errorf("made %d requests and got period end %q, want 1 request and 2023-07-31", calls, got.PeriodEndsOn)
	}
	want := &VATReturnBreakdown{
		Title: "VAT Return 01 May 23 to 31 Jul 23",
		Rows: []VATReturnBreakdownRow{{
			Title:     "VAT due on sales and other outputs",
			Value:     "9658.60",
			Key:       "vatDueSales",
			BoxNumber: 1,
		}},
	}
	if !reflect.DeepEqual(got.Breakdown, want) {
		t.Errorf("breakdown = %+v, want %+v", got.Breakdown, want)
	}
}

func TestGetVATReturnRejectsInvalidDate(t *testing.T) {
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			t.Fatalf("invalid period-end date triggered an HTTP request: %s", req.URL)
			return nil, nil
		}),
	}}

	for _, date := range []string{"", "2026-02-30", "30-02-2026"} {
		if _, err := client.GetVATReturn(date); err == nil {
			t.Errorf("GetVATReturn(%q) returned no error", date)
		}
	}
}

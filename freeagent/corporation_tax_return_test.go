package freeagent

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

func TestCorpTaxReturns(t *testing.T) {
	const fixture = `{
		"url":"https://api.freeagent.com/v2/corporation_tax_returns/2023-12-31",
		"period_starts_on":"2023-01-01",
		"period_ends_on":"2023-12-31",
		"filing_due_on":"2024-12-31",
		"filing_status":"filed",
		"filed_at":"2024-09-10T10:30:00Z",
		"filed_reference":"00000000001",
		"amount_due":"2724.03",
		"payment_due_on":"2024-10-01",
		"payment_status":"unpaid"
	}`
	want := []CorpTaxReturn{{
		URL:            "https://api.freeagent.com/v2/corporation_tax_returns/2023-12-31",
		PeriodStartsOn: "2023-01-01",
		PeriodEndsOn:   "2023-12-31",
		FilingDueOn:    "2024-12-31",
		FilingStatus:   "filed",
		FiledAt:        "2024-09-10T10:30:00Z",
		FiledReference: "00000000001",
		AmountDue:      "2724.03",
		PaymentDueOn:   "2024-10-01",
		PaymentStatus:  "unpaid",
	}}

	t.Run("list", func(t *testing.T) {
		calls := 0
		client := &Client{HTTPClient: &http.Client{
			Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
				calls++
				endpoint, _, _ := strings.Cut(req.URL.String(), "?")
				if req.Method != http.MethodGet || endpoint != BaseURL+"/corporation_tax_returns" {
					t.Fatalf("request = %s %s, want GET /corporation_tax_returns", req.Method, req.URL)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"corporation_tax_returns":[` + fixture + `]}`))}, nil
			}),
		}}
		got, err := client.ListCorpTaxReturns()
		if err != nil {
			t.Fatal(err)
		}
		if calls != 1 || !slices.Equal(got, want) {
			t.Errorf("made %d requests and got %+v; want 1 request and %+v", calls, got, want)
		}
	})

	t.Run("get", func(t *testing.T) {
		calls := 0
		client := &Client{HTTPClient: &http.Client{
			Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
				calls++
				if endpoint := BaseURL + "/corporation_tax_returns/2023-12-31"; req.Method != http.MethodGet || req.URL.String() != endpoint {
					t.Fatalf("request = %s %s, want GET %s", req.Method, req.URL, endpoint)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"corporation_tax_return":` + fixture + `}`))}, nil
			}),
		}}
		got, err := client.GetCorpTaxReturn("2023-12-31")
		if err != nil {
			t.Fatal(err)
		}
		if calls != 1 || got != want[0] {
			t.Errorf("made %d requests and got %+v; want 1 request and %+v", calls, got, want[0])
		}
	})
}

func TestGetCorpTaxReturnRejectsInvalidDate(t *testing.T) {
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			t.Fatalf("invalid period-end date triggered an HTTP request: %s", req.URL)
			return nil, nil
		}),
	}}
	for _, date := range []string{"", "2026-02-30", "31-12-2023"} {
		if _, err := client.GetCorpTaxReturn(date); err == nil {
			t.Errorf("GetCorpTaxReturn(%q) returned no error", date)
		}
	}
}

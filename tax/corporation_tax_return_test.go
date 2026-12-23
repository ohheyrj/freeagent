package tax

import (
	"slices"
	"testing"

	"github.com/ohheyrj/go-freeagent/internal/testutil"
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
		client := testutil.MockSingleGET(t, "/corporation_tax_returns?page=1&per_page=100", `{"corporation_tax_returns":[`+fixture+`]}`)
		got, err := ListCorpTaxReturns(t.Context(), client)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, want) {
			t.Errorf("got %+v; want %+v", got, want)
		}
	})

	t.Run("get", func(t *testing.T) {
		client := testutil.MockSingleGET(t, "/corporation_tax_returns/2023-12-31", `{"corporation_tax_return":`+fixture+`}`)
		got, err := GetCorpTaxReturn(t.Context(), client, "2023-12-31")
		if err != nil {
			t.Fatal(err)
		}
		if got != want[0] {
			t.Errorf("got %+v; want %+v", got, want[0])
		}
	})
}

func TestGetCorpTaxReturnRejectsInvalidDate(t *testing.T) {
	client := testutil.NoRequests(t)
	for _, date := range []string{"", "2026-02-30", "31-12-2023"} {
		if _, err := GetCorpTaxReturn(t.Context(), client, date); err == nil {
			t.Errorf("GetCorpTaxReturn(%q) returned no error", date)
		}
	}
}

func TestGetCorpTaxReturnRejectsMalformedJSON(t *testing.T) {
	client := testutil.MockSingleGET(t, "/corporation_tax_returns/2024-04-05", "{")
	if _, err := GetCorpTaxReturn(t.Context(), client, "2024-04-05"); err == nil {
		t.Fatal("expected an error for malformed JSON")
	}
}

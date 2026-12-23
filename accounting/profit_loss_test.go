package accounting

import (
	"slices"
	"testing"

	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestGetProfitAndLossSummary(t *testing.T) {
	client := testutil.MockSingleGET(t, "/accounting/profit_and_loss/summary", `{
		"profit_and_loss_summary": {
			"from":"2025-04-01", "to":"2025-09-30", "income":"1000.00", "expenses":"1250.50",
			"operating_profit":"-250.50", "retained_profit":"-300.50",
			"retained_profit_brought_forward":"1000.00", "retained_profit_carried_forward":"699.50",
			"less":[{"title":"Dividends", "total":"50.00"}]
		}
	}`)
	got, err := GetProfitAndLossSummary(t.Context(), client)
	if err != nil {
		t.Fatal(err)
	}
	if got.From != "2025-04-01" || got.To != "2025-09-30" || got.Income != "1000.00" || got.Expenses != "1250.50" ||
		got.OperatingProfit != "-250.50" || got.RetainedProfit != "-300.50" ||
		got.RetainedProfitBroughtForward != "1000.00" || got.RetainedProfitCarriedForward != "699.50" {
		t.Errorf("unexpected summary: %+v", got)
	}
	if want := []ProfitAndLossLess{{Title: "Dividends", Total: "50.00"}}; !slices.Equal(got.Less, want) {
		t.Errorf("less = %+v, want %+v", got.Less, want)
	}
}

func TestGetProfitAndLossSummaryRejectsMalformedJSON(t *testing.T) {
	client := testutil.MockSingleGET(t, "/accounting/profit_and_loss/summary", "{")
	if _, err := GetProfitAndLossSummary(t.Context(), client); err == nil {
		t.Fatal("expected an error for malformed JSON")
	}
}

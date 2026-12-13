package vatreturns

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/ohheyrj/freeagent/freeagent"
)

func TestGetCommand(t *testing.T) {
	const periodEndsOn = "2026-09-30"
	vat := freeagent.VATReturn{
		PeriodStartsOn: "2026-07-01",
		PeriodEndsOn:   periodEndsOn,
		FilingDueOn:    "2026-11-07",
		FilingStatus:   "filed",
		Payments:       []freeagent.VATReturnPayment{{Label: "Payment Due", AmountDue: "5914.35", DueOn: "2026-11-07", Status: "unpaid"}},
		Breakdown: &freeagent.VATReturnBreakdown{
			Title: "VAT Return 01 Jul 26 to 30 Sep 26",
			Rows: []freeagent.VATReturnBreakdownRow{{
				BoxNumber: 5,
				Title:     "Net VAT due",
				Value:     "5450.90",
			}},
		},
	}
	for _, format := range []string{"table", "table without breakdown", "json"} {
		t.Run(format, func(t *testing.T) {
			calls := 0
			cmd := newGetCommand(func(date string) (freeagent.VATReturn, error) {
				calls++
				if date != periodEndsOn {
					t.Errorf("period end = %q, want %q", date, periodEndsOn)
				}
				if format == "table without breakdown" {
					withoutBreakdown := vat
					withoutBreakdown.Breakdown = nil
					return withoutBreakdown, nil
				}
				return vat, nil
			})
			var out bytes.Buffer
			cmd.SetOut(&out)
			args := []string{periodEndsOn}
			if format == "json" {
				args = append(args, "--json")
			}
			cmd.SetArgs(args)
			if err := cmd.Execute(); err != nil {
				t.Fatal(err)
			}
			if calls != 1 {
				t.Errorf("lookups = %d, want 1", calls)
			}
			if format == "json" {
				var got freeagent.VATReturn
				if err := json.Unmarshal(out.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, vat) {
					t.Errorf("unexpected JSON: %s", out.String())
				}
				return
			}
			summary, details, ok := strings.Cut(out.String(), "\n\n")
			if !ok {
				t.Fatalf("want summary followed by details: %s", out.String())
			}
			for _, want := range []string{"2026-07-01", periodEndsOn, "2026-11-07", "filed", "Payment Due", "5914.35", "unpaid"} {
				if !strings.Contains(summary, want) {
					t.Errorf("summary missing %q: %s", want, summary)
				}
			}
			if format == "table without breakdown" {
				if !strings.Contains(details, "No VAT breakdown returned") {
					t.Errorf("missing notice for absent breakdown: %s", details)
				}
				return
			}
			for _, want := range []string{vat.Breakdown.Title, "BOX", "Net VAT due", "5450.90"} {
				if !strings.Contains(details, want) {
					t.Errorf("breakdown missing %q: %s", want, details)
				}
			}
		})
	}
}

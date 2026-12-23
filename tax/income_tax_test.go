package tax

import (
	"reflect"
	"testing"

	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestSelfAssessmentReturns(t *testing.T) {
	const period = "2024-04-05"
	const endpoint = "/users/119/self_assessment_returns"
	const fixture = `{"period_ends_on":"2024-04-05","filing_status":"unfiled","payments":[
		{"label":"Payment on Account","amount_due":"3009.00","due_on":"2024-07-31","status":"unpaid"},
		{"label":"Balancing Payment","amount_due":"-6018.02","due_on":"2025-01-31"}
	]}`
	want := []SelfAssessmentReturn{{
		PeriodEndsOn: period,
		FilingStatus: "unfiled",
		Payments: []SelfAssessmentPayment{
			{Label: "Payment on Account", AmountDue: "3009.00", DueOn: "2024-07-31", Status: "unpaid"},
			{Label: "Balancing Payment", AmountDue: "-6018.02", DueOn: "2025-01-31"},
		},
	}}
	for _, tt := range []struct {
		name, path, body string
		list             bool
	}{
		{"list", endpoint + "?page=1&per_page=100", `{"self_assessment_returns":[` + fixture + `]}`, true},
		{"get", endpoint + "/" + period, `{"self_assessment_return":` + fixture + `}`, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := testutil.MockSingleGET(t, tt.path, tt.body)
			var got []SelfAssessmentReturn
			var err error
			if tt.list {
				got, err = ListSelfAssessmentReturns(t.Context(), client, "119")
			} else {
				var ret SelfAssessmentReturn
				ret, err = GetSelfAssessmentReturn(t.Context(), client, "119", period)
				got = []SelfAssessmentReturn{ret}
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestGetSelfAssessmentReturnRejectsInvalidDate(t *testing.T) {
	client := testutil.NoRequests(t)
	if _, err := GetSelfAssessmentReturn(t.Context(), client, "119", "2026-02-30"); err == nil {
		t.Error("expected an error for an invalid period-end date")
	}
}

func TestSelfAssessmentReturnsRejectInvalidUserID(t *testing.T) {
	client := testutil.NoRequests(t)
	for _, id := range []string{"", "0", "-1", "me", "119/returns", "18446744073709551616"} {
		if _, err := ListSelfAssessmentReturns(t.Context(), client, id); err == nil {
			t.Errorf("ListSelfAssessmentReturns accepted user ID %q", id)
		}
		if _, err := GetSelfAssessmentReturn(t.Context(), client, id, "2024-04-05"); err == nil {
			t.Errorf("GetSelfAssessmentReturn accepted user ID %q", id)
		}
	}
}

func TestGetSelfAssessmentReturnRejectsMalformedJSON(t *testing.T) {
	client := testutil.MockSingleGET(t, "/users/119/self_assessment_returns/2024-04-05", "{")
	if _, err := GetSelfAssessmentReturn(t.Context(), client, "119", "2024-04-05"); err == nil {
		t.Fatal("expected an error for malformed JSON")
	}
}

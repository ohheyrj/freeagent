package freeagent

import (
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func TestCurrentUserSelfAssessmentReturns(t *testing.T) {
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
		{"list", endpoint, `{"self_assessment_returns":[` + fixture + `]}`, true},
		{"get", endpoint + "/" + period, `{"self_assessment_return":` + fixture + `}`, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			client := &Client{HTTPClient: &http.Client{
				Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
					calls++
					var body string
					wantURL := BaseURL + "/users/me"
					switch calls {
					case 1:
						body = `{"user":{"url":"https://api.freeagent.com/v2/users/119?source=profile"}}`
					case 2:
						wantURL = BaseURL + tt.path
						if tt.list {
							wantURL += "?page=1&per_page=100"
						}
						body = tt.body
					default:
						t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
					}
					if req.Method != http.MethodGet || req.URL.String() != wantURL {
						t.Fatalf("request %d = %s %s, want GET %s", calls, req.Method, req.URL, wantURL)
					}
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
				}),
			}}

			var got []SelfAssessmentReturn
			var err error
			if tt.list {
				got, err = client.ListCurrentUserSelfAssessmentReturns()
			} else {
				var ret SelfAssessmentReturn
				ret, err = client.GetCurrentUserSelfAssessmentReturn(period)
				got = []SelfAssessmentReturn{ret}
			}
			if err != nil {
				t.Fatal(err)
			}
			if calls != 2 || !reflect.DeepEqual(got, want) {
				t.Errorf("made %d requests and got %+v, want 2 requests and %+v", calls, got, want)
			}
		})
	}
}

func TestGetCurrentUserSelfAssessmentReturnRejectsInvalidDate(t *testing.T) {
	client := &Client{HTTPClient: &http.Client{
		Transport: timeslipTransport(func(req *http.Request) (*http.Response, error) {
			t.Fatalf("invalid period-end date triggered an HTTP request: %s", req.URL)
			return nil, nil
		}),
	}}
	if _, err := client.GetCurrentUserSelfAssessmentReturn("2026-02-30"); err == nil {
		t.Error("expected an error for an invalid period-end date")
	}
}

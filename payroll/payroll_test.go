package payroll

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestList(t *testing.T) {
	c := testutil.MockSingleGET(t, "/payroll/2026", `{
 "periods":[{"period":0,"frequency":"Monthly","dated_on":"2025-04-25","status":"filed","employment_allowance_claimed":true}],
 "payments":[{"due_on":"2025-05-22","amount_due":"738.19","status":"unpaid"}]}`)
	got, err := List(t.Context(), c, 2026)
	if err != nil || len(got.Periods) != 1 || len(got.Payments) != 1 {
		t.Fatalf("got %+v, %v", got, err)
	}
	p := got.Periods[0]
	if p.Number != 0 || p.Frequency != "Monthly" || p.DatedOn != "2025-04-25" || p.Status != "filed" || !p.EmploymentAllowanceClaimed || p.Payslips != nil {
		t.Errorf("unexpected period: %+v", p)
	}
	if got.Payments[0] != (Payment{DueOn: "2025-05-22", AmountDue: "738.19", Status: "unpaid"}) {
		t.Errorf("unexpected payment: %+v", got.Payments[0])
	}
}

func TestTaxYearEnvelope(t *testing.T) {
	for _, body := range []string{`{"periods":[]}`, `{"payments":[]}`, `{"periods":[],"payments":[]}`} {
		if _, err := List(t.Context(), testutil.MockSingleGET(t, "/payroll/2026", body), 2026); err != nil {
			t.Errorf("%s: %v", body, err)
		}
	}
	for _, body := range []string{"", `{}`, `{"periods":null,"payments":null}`, `{"periods":{}}`, `{`} {
		if _, err := List(t.Context(), testutil.MockSingleGET(t, "/payroll/2026", body), 2026); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}

func TestGet(t *testing.T) {
	for _, n := range []int{0, 11} {
		body := fmt.Sprintf(`{"period":{"period":%d,"payslips":[{
 "user":"https://api.freeagent.com/v2/users/86","tax_code":"1100L","basic_pay":"2500.00",
 "employee_ni":"12.50","employer_pension_percentage":"3.5","week_1_month_1_basis":true,
 "deductions_subject_to_nic_but_not_paye":"1.20","leaving_payslip":true}]}}`, n)
		c := testutil.MockSingleGET(t, fmt.Sprintf("/payroll/2026/%d", n), body)
		got, err := Get(t.Context(), c, 2026, n)
		if err != nil || got.Number != n || len(got.Payslips) != 1 {
			t.Fatalf("period %d: got %+v, %v", n, got, err)
		}
		p := got.Payslips[0]
		if p.UserURL != freeagent.DefaultBaseURL+"/users/86" || p.TaxCode != "1100L" || p.BasicPay != "2500.00" || p.EmployeeNI != "12.50" || p.EmployerPensionPercentage != "3.5" || !p.Week1Month1Basis || p.DeductionsSubjectToNICButNotPAYE != "1.20" || !p.LeavingPayslip {
			t.Errorf("unexpected payslip: %+v", p)
		}
	}
}

func TestSetPaymentStatus(t *testing.T) {
	for _, tc := range []struct {
		action               PaymentStatus
		method, path, status string
	}{
		{MarkAsPaid, http.MethodPut, "mark_as_paid", "paid"},
		{MarkAsUnpaid, http.MethodGet, "mark_as_unpaid", "unpaid"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			calls := 0
			c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
				calls++
				want := freeagent.DefaultBaseURL + "/payroll/2026/payments/2025-05-22/" + tc.path
				if r.Method != tc.method || r.URL.String() != want || r.Body != nil {
					t.Fatalf("unexpected request: %s %s, body present: %t", r.Method, r.URL, r.Body != nil)
				}
				body := fmt.Sprintf(`{"periods":[{"period":1}],"payments":[{"due_on":"2025-05-22","status":%q}]}`, tc.status)
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}}
			got, err := SetPaymentStatus(t.Context(), c, 2026, "2025-05-22", tc.action)
			if err != nil || calls != 1 || len(got.Periods) != 1 || len(got.Payments) != 1 || got.Payments[0].Status != tc.status {
				t.Fatalf("got %+v, %v after %d requests", got, err, calls)
			}
		})
	}
}

func TestInvalidInputs(t *testing.T) {
	c := testutil.NoRequests(t)
	if _, err := List(t.Context(), c, 99); err == nil {
		t.Error("accepted invalid year")
	}
	for _, tc := range []struct{ year, period int }{{0, 1}, {2026, -1}, {2026, 12}} {
		if _, err := Get(t.Context(), c, tc.year, tc.period); err == nil {
			t.Errorf("accepted %+v", tc)
		}
	}
	for _, tc := range []struct {
		year   int
		date   string
		action PaymentStatus
	}{{10000, "2025-05-22", MarkAsPaid}, {2026, "2025-02-29", MarkAsUnpaid}, {2026, "2025-05-22", "paid"}} {
		if _, err := SetPaymentStatus(t.Context(), c, tc.year, tc.date, tc.action); err == nil {
			t.Errorf("accepted %+v", tc)
		}
	}
}

func TestPayrollAPIErrors(t *testing.T) {
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusForbidden, Body: http.NoBody}, nil
	})}}
	_, listErr := List(t.Context(), c, 2026)
	_, getErr := Get(t.Context(), c, 2026, 0)
	_, setErr := SetPaymentStatus(t.Context(), c, 2026, "2025-05-22", MarkAsPaid)
	for op, err := range map[string]error{"List": listErr, "Get": getErr, "SetPaymentStatus": setErr} {
		var apiErr *freeagent.APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
			t.Errorf("%s: expected 403, got %v", op, err)
		}
	}
}

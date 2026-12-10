package bankaccounts

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"strings"
	"testing"

	"github.com/ohheyrj/freeagent/freeagent"
)

const explainTransactionFixture = `{"bank_transaction":{"dated_on":"2026-12-07","amount":"-10.80","unexplained_amount":"-10.8"}}`

func TestExplainDryRun(t *testing.T) {
	const categoryURL = "https://api.freeagent.com/v2/categories/285"
	calls := 0
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: explanationsTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			if calls == 2 && req.Method == http.MethodGet && req.URL.String() == freeagent.BaseURL+"/bank_transactions/23" {
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(explainTransactionFixture))}, nil
			}
			if calls != 1 || req.Method != http.MethodGet || req.URL.String() != freeagent.BaseURL+"/categories" {
				t.Fatalf("unexpected dry-run request %d: %s %s", calls, req.Method, req.URL)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body: io.NopCloser(strings.NewReader(`{
					"admin_expenses_categories": [{
						"nominal_code": "285",
						"url": "` + categoryURL + `"
					}]
				}`)),
			}, nil
		}),
	}}

	cmd := newExplainCommand(func() (*freeagent.Client, error) {
		return client, nil
	})
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{
		"--transaction=23",
		"--category=285",
		"--description=Software subscription",
		"--dry-run",
	})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Errorf("dry-run made %d requests, want 2", calls)
	}

	var payload map[string]map[string]string
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("decode dry-run output: %v", err)
	}
	want := map[string]string{
		"bank_transaction": strings.TrimRight(freeagent.BaseURL, "/") + "/bank_transactions/23",
		"category":         categoryURL,
		"dated_on":         "2026-12-07",
		"gross_value":      "-10.80",
		"description":      "Software subscription",
	}
	if len(payload) != 1 || !maps.Equal(payload["bank_transaction_explanation"], want) {
		t.Errorf("dry-run payload = %s, want bank_transaction_explanation with %v", out.String(), want)
	}
}

func TestExplainCreatesExplanation(t *testing.T) {
	const categoryURL = "https://api.freeagent.com/v2/categories/285"
	transactionURL := strings.TrimRight(freeagent.BaseURL, "/") + "/bank_transactions/23"
	location := freeagent.BaseURL + "/bank_transaction_explanations/31"

	calls := 0
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: explanationsTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			switch calls {
			case 1:
				if req.Method != http.MethodGet || req.URL.String() != freeagent.BaseURL+"/categories" {
					t.Fatalf("first request = %s %s, want GET /categories", req.Method, req.URL)
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Body: io.NopCloser(strings.NewReader(`{
						"admin_expenses_categories": [{"nominal_code": "285", "url": "` + categoryURL + `"}]
					}`)),
				}, nil
			case 2:
				if req.Method != http.MethodGet || req.URL.String() != transactionURL {
					t.Fatalf("second request = %s %s, want GET %s", req.Method, req.URL, transactionURL)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(explainTransactionFixture))}, nil
			case 3:
				if req.Method != http.MethodPost || req.URL.String() != freeagent.BaseURL+"/bank_transaction_explanations" {
					t.Fatalf("third request = %s %s, want POST /bank_transaction_explanations", req.Method, req.URL)
				}
				var payload map[string]map[string]string
				if req.Body == nil {
					t.Fatal("POST request has no body")
				}
				defer req.Body.Close()
				if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
					t.Fatalf("decode POST body: %v", err)
				}
				want := map[string]string{
					"bank_transaction": transactionURL,
					"category":         categoryURL,
					"dated_on":         "2026-12-07",
					"gross_value":      "-10.80",
					"description":      "Software subscription",
				}
				if len(payload) != 1 || !maps.Equal(payload["bank_transaction_explanation"], want) {
					t.Errorf("POST payload = %v, want bank_transaction_explanation with %v", payload, want)
				}
				return &http.Response{
					StatusCode: http.StatusCreated,
					Header:     http.Header{"Location": {location}},
					Body: io.NopCloser(strings.NewReader(`{
						"bank_transaction_explanation": {"category": "` + categoryURL + `"}
					}`)),
				}, nil
			default:
				t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
				return nil, nil
			}
		}),
	}}

	cmd := newExplainCommand(func() (*freeagent.Client, error) { return client, nil })
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{
		"--transaction=23",
		"--category=285",
		"--description=Software subscription",
	})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if calls != 3 {
		t.Errorf("made %d requests, want 3", calls)
	}
	if want := "Created explanation " + location + "\n"; out.String() != want {
		t.Errorf("output = %q, want %q", out.String(), want)
	}
}

func TestExplainRejectsPartiallyExplainedPayment(t *testing.T) {
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: explanationsTransport(func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet {
				t.Fatalf("unexpected write: %s %s", req.Method, req.URL)
			}
			var body string
			switch req.URL.String() {
			case freeagent.BaseURL + "/categories":
				body = `{"admin_expenses_categories":[{"nominal_code":"285","url":"https://api.freeagent.com/v2/categories/285"}]}`
			case freeagent.BaseURL + "/bank_transactions/23":
				body = strings.Replace(explainTransactionFixture, `"unexplained_amount":"-10.8"`, `"unexplained_amount":"-5.00"`, 1)
			default:
				t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
		}),
	}}

	cmd := newExplainCommand(func() (*freeagent.Client, error) { return client, nil })
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{"--transaction=23", "--category=285", "--description=Software subscription"})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "not fully unexplained") {
		t.Fatalf("error = %v, want partially explained payment rejection", err)
	}
}

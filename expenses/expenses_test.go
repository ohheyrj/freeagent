package expenses

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func expenseTestClient(handler func(*http.Request) *http.Response) *freeagent.Client {
	return &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
			return handler(req), nil
		}),
	}}
}

func expenseResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestList(t *testing.T) {
	for _, tc := range []struct {
		name    string
		opts    ListOptions
		filters url.Values
	}{
		{"default", ListOptions{}, url.Values{}},
		{"recurring", ListOptions{View: "recurring"}, url.Values{"view": {"recurring"}}},
		{"filtered", ListOptions{
			View: "recent", ProjectID: "7", FromDate: "2026-01-01", ToDate: "2026-01-31", UpdatedSince: "2026-01-02T12:30:00+01:00",
		}, url.Values{
			"view": {"recent"}, "project": {freeagent.DefaultBaseURL + "/projects/7"},
			"from_date": {"2026-01-01"}, "to_date": {"2026-01-31"}, "updated_since": {"2026-01-02T12:30:00+01:00"},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			client := expenseTestClient(func(req *http.Request) *http.Response {
				calls++
				tc.filters.Set("page", strconv.Itoa(calls))
				tc.filters.Set("per_page", "100")
				want := freeagent.DefaultBaseURL + "/expenses?" + tc.filters.Encode()
				if req.Method != http.MethodGet || req.URL.String() != want {
					t.Fatalf("got %s %s, want GET %s", req.Method, req.URL, want)
				}
				if calls == 1 {
					res := expenseResponse(http.StatusOK, `{"expenses":[{"description":"first"}]}`)
					res.Header.Set("X-Total-Count", "101")
					return res
				}
				return expenseResponse(http.StatusOK, `{"expenses":[{"description":"second"}]}`)
			})
			got, err := List(t.Context(), client, tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			if calls != 2 || len(got) != 2 || got[0].Description != "first" || got[1].Description != "second" {
				t.Fatalf("got %d requests and expenses %+v, want both pages in order", calls, got)
			}
		})
	}
}

func TestListRejectsInvalidView(t *testing.T) {
	client := expenseTestClient(func(req *http.Request) *http.Response {
		t.Fatalf("invalid view triggered request to %s", req.URL)
		return nil
	})
	if _, err := List(t.Context(), client, ListOptions{View: "invalid"}); err == nil {
		t.Fatal("expected invalid view error")
	}
}

func TestGet(t *testing.T) {
	client := expenseTestClient(func(req *http.Request) *http.Response {
		if req.Method != http.MethodGet || req.URL.String() != freeagent.DefaultBaseURL+"/expenses/42" {
			t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
		}
		return expenseResponse(http.StatusOK, `{"expense":{
			"url":"https://api.freeagent.com/v2/expenses/42", "description":"Train ticket", "gross_value":"-25.00",
			"attachment":{"url":"https://api.freeagent.com/v2/attachments/9","file_name":"receipt.png","file_size":124}
		}}`)
	})
	got, err := Get(t.Context(), client, "42")
	if err != nil {
		t.Fatal(err)
	}
	if got.ExpenseURL != freeagent.DefaultBaseURL+"/expenses/42" || got.Description != "Train ticket" || got.GrossValue != "-25.00" {
		t.Errorf("unexpected expense: %+v", got)
	}
	want := Attachment{URL: freeagent.DefaultBaseURL + "/attachments/9", FileName: "receipt.png", FileSize: 124}
	if got.Attachment == nil || *got.Attachment != want {
		t.Errorf("attachment = %+v, want %+v", got.Attachment, want)
	}
}

func TestGetRejectsInvalidID(t *testing.T) {
	client := expenseTestClient(func(req *http.Request) *http.Response {
		t.Fatalf("invalid ID triggered request to %s", req.URL)
		return nil
	})
	for _, id := range []string{"", "0", "-1", "abc", "42/receipt"} {
		if _, err := Get(t.Context(), client, id); err == nil {
			t.Errorf("Get(%q) returned no error", id)
		}
	}
}

func TestGetNotFound(t *testing.T) {
	client := expenseTestClient(func(*http.Request) *http.Response {
		return expenseResponse(http.StatusNotFound, "")
	})
	if _, err := Get(t.Context(), client, "42"); err == nil || !strings.Contains(err.Error(), "api error 404") {
		t.Fatalf("expected API error 404, got %v", err)
	}
}

func TestCreate(t *testing.T) {
	for _, tc := range []struct {
		name       string
		attachment *ExpenseAttachment
		fileURL    string
	}{
		{"no receipt", nil, ""},
		{"upload", &ExpenseAttachment{Data: []byte{0, 255}, FileName: "receipt.png", ContentType: "image/png"}, ""},
		{"existing file", nil, freeagent.DefaultBaseURL + "/attachments/9"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := CreateOptions{
				ExpenseFields: ExpenseFields{UserURL: freeagent.DefaultBaseURL + "/users/1", Category: freeagent.DefaultBaseURL + "/categories/285", DatedOn: "2026-12-01", Description: "Train ticket", GrossValue: "-25.00"},
				Attachment:    tc.attachment, FileURL: tc.fileURL,
			}
			client := expenseTestClient(func(req *http.Request) *http.Response {
				if req.Method != http.MethodPost || req.URL.String() != freeagent.DefaultBaseURL+"/expenses" || req.Body == nil {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
				}
				var got map[string]any
				if err := json.NewDecoder(req.Body).Decode(&got); err != nil {
					t.Fatal(err)
				}
				fields := map[string]any{
					"user": opts.UserURL, "category": opts.Category, "dated_on": opts.DatedOn,
					"description": opts.Description, "gross_value": -25.0, "have_vat_receipt": false,
				}
				if tc.attachment != nil {
					fields["attachment"] = map[string]any{"data": "AP8=", "file_name": "receipt.png", "content_type": "image/png"}
				}
				if tc.fileURL != "" {
					fields["file"] = tc.fileURL
				}
				if want := map[string]any{"expense": fields}; !reflect.DeepEqual(got, want) {
					t.Errorf("payload = %#v, want %#v", got, want)
				}
				res := expenseResponse(http.StatusCreated, `{"expense":{"description":"Train ticket"}}`)
				res.Header.Set("Location", freeagent.DefaultBaseURL+"/expenses/42")
				return res
			})
			got, err := Create(t.Context(), client, opts)
			if err != nil {
				t.Fatal(err)
			}
			if got.ExpenseURL != freeagent.DefaultBaseURL+"/expenses/42" || got.Description != opts.Description {
				t.Errorf("unexpected created expense: %+v", got)
			}
		})
	}
}

func TestCreateAPIError(t *testing.T) {
	client := expenseTestClient(func(*http.Request) *http.Response {
		return expenseResponse(http.StatusUnprocessableEntity, `{"errors":[{"message":"Invalid category"}]}`)
	})
	if _, err := Create(t.Context(), client, CreateOptions{}); err == nil || !strings.Contains(err.Error(), "api error 422") {
		t.Fatalf("expected API error 422, got %v", err)
	}
}

func TestCreateRejectsInvalidAttachment(t *testing.T) {
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
			t.Fatalf("invalid attachment triggered a request to %s", req.URL)
			return nil, nil
		}),
	}}
	valid := ExpenseAttachment{Data: []byte("receipt"), FileName: "receipt.png", ContentType: "image/png"}
	for _, tc := range []struct {
		name   string
		change func(*CreateOptions)
		want   string
	}{
		{"both sources", func(o *CreateOptions) { o.FileURL = freeagent.DefaultBaseURL + "/attachments/1" }, "cannot both"},
		{"empty data", func(o *CreateOptions) { o.Attachment.Data = nil }, "data is required"},
		{"too large", func(o *CreateOptions) { o.Attachment.Data = make([]byte, 5_000_001) }, "5 MB"},
		{"missing filename", func(o *CreateOptions) { o.Attachment.FileName = "" }, "filename"},
		{"unsupported type", func(o *CreateOptions) { o.Attachment.ContentType = "text/plain" }, "unsupported"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			attachment := valid
			opts := CreateOptions{Attachment: &attachment}
			tc.change(&opts)
			if _, err := Create(t.Context(), client, opts); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want error containing %q", err, tc.want)
			}
		})
	}
}

func TestValidateExpenseAttachment(t *testing.T) {
	for _, url := range []string{"", freeagent.DefaultBaseURL + "/attachments/1"} {
		if err := validateExpenseAttachment(nil, url); err != nil {
			t.Errorf("file %q: %v", url, err)
		}
	}
	attachment := ExpenseAttachment{Data: make([]byte, 5_000_000), FileName: "receipt"}
	for _, mime := range []string{"image/png", "image/x-png", "image/jpeg", "image/jpg", "image/gif", "application/x-pdf"} {
		attachment.ContentType = mime
		if err := validateExpenseAttachment(&attachment, ""); err != nil {
			t.Errorf("%s at size limit: %v", mime, err)
		}
	}
}

func TestCreateMalformedResponse(t *testing.T) {
	c := expenseTestClient(func(req *http.Request) *http.Response {
		req.Body.Close()
		return expenseResponse(http.StatusCreated, "{")
	})
	if _, err := Create(t.Context(), c, CreateOptions{}); err == nil || !strings.Contains(err.Error(), "decode created expense") {
		t.Errorf("expected decoding error, got %v", err)
	}
}

func TestListRejectsInvalidProjectID(t *testing.T) {
	if _, err := List(t.Context(), testutil.NoRequests(t), ListOptions{ProjectID: "0"}); err == nil {
		t.Fatal("accepted zero project ID")
	}
}

func TestDelete(t *testing.T) {
	testutil.CheckDelete(t, Delete, "expense ID", "42", "/expenses/42")
}

func TestGetMileageSettings(t *testing.T) {
	const path = "/expenses/mileage_settings"
	c := testutil.MockSingleGET(t, path, `{"mileage_settings":{
 "engine_type_and_size_options":[{"from":"2025-01-01","to":"2025-12-31","value":{"Electric (Home charger)":["All"],"Petrol":["Small","Large"]}}],
 "mileage_rates":[{"from":"2025-01-01","to":"2025-12-31","value":{"basic_rate_limit":10000,"Car":{"basic_rate":"0.450","additional_rate":"0.25"},"Bicycle":{"basic_rate":"0.20"},"Motorcycle":{"basic_rate":"0.24"}}}]}}`)
	got, err := GetMileageSettings(t.Context(), c)
	if err != nil || len(got.EngineTypeAndSizeOptions) != 1 || len(got.MileageRates) != 1 {
		t.Fatalf("settings: %+v, %v", got, err)
	}
	engines := got.EngineTypeAndSizeOptions[0]
	if sizes := engines.Value["Electric (Home charger)"]; len(sizes) != 1 || sizes[0] != "All" || len(engines.Value["Petrol"]) != 2 {
		t.Errorf("engine options: %+v", engines)
	}
	period := got.MileageRates[0]
	rates := period.Value
	if period.From != "2025-01-01" || period.To != "2025-12-31" || rates.BasicRateLimit != 10000 || rates.Car.BasicRate != "0.450" || rates.Car.AdditionalRate != "0.25" || rates.Bicycle.BasicRate != "0.20" || rates.Motorcycle.BasicRate != "0.24" {
		t.Errorf("period: %+v", period)
	}
	testutil.CheckGETErrors(t, GetMileageSettings, path, "mileage_settings")
}

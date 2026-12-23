package bills

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func validBill() CreateOptions {
	return CreateOptions{Contact: freeagent.DefaultBaseURL + "/contacts/1", Reference: "REF100", DatedOn: "2026-01-01", DueOn: "2026-01-31", BillItems: []BillItemOptions{{Category: freeagent.DefaultBaseURL + "/categories/609", TotalValue: "100.00"}}}
}

func TestCreate(t *testing.T) {
	opts := validBill()
	opts.Attachment = &BillAttachment{Data: []byte("abc"), FileName: "bill.pdf", ContentType: "application/x-pdf"}
	opts.InputTotalValuesIncTax = new(bool)
	const location = freeagent.DefaultBaseURL + "/bills/42"
	calls := 0
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		defer r.Body.Close()
		if r.Method != "POST" || r.URL.String() != freeagent.DefaultBaseURL+"/bills" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL)
		}
		var payload struct {
			Bill struct {
				Contact string
				Items   []struct {
					Amount string `json:"total_value"`
				} `json:"bill_items"`
				Attachment struct{ Data string }
				Inclusive  *bool `json:"input_total_values_inc_tax"`
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		b := payload.Bill
		if b.Contact != opts.Contact || len(b.Items) != 1 || b.Items[0].Amount != "100.00" || b.Attachment.Data != "YWJj" || b.Inclusive == nil || *b.Inclusive {
			t.Fatalf("unexpected bill: %+v", b)
		}
		return &http.Response{StatusCode: 201, Header: http.Header{"Location": {location}}, Body: http.NoBody}, nil
	})}}
	got, err := Create(t.Context(), c, opts)
	if err != nil || got.URL != location || calls != 1 {
		t.Fatalf("got %+v, %v after %d requests", got, err, calls)
	}
}

func TestInvalidBillDoesNotPost(t *testing.T) {
	for _, tc := range []struct {
		want   string
		change func(*CreateOptions)
	}{
		{"contact", func(o *CreateOptions) { o.Contact = " " }},
		{"reference", func(o *CreateOptions) { o.Reference = "" }},
		{"payment_reference", func(o *CreateOptions) { o.PaymentReference = "bad-ref" }},
		{"payment_reference", func(o *CreateOptions) { o.PaymentReference = strings.Repeat("a", 19) }},
		{"dated_on", func(o *CreateOptions) { o.DatedOn = "2026-02-29" }},
		{"due_on", func(o *CreateOptions) { o.DueOn = "" }},
		{"recurring_end_date", func(o *CreateOptions) { o.RecurringEndDate = "bad" }},
		{"rebill_type", func(o *CreateOptions) { o.RebillType = "invalid" }},
		{"rebill_factor", func(o *CreateOptions) { o.RebillType = "markup" }},
		{"40", func(o *CreateOptions) { o.BillItems = nil }},
		{"40", func(o *CreateOptions) { o.BillItems = make([]BillItemOptions, 41) }},
		{"item 2: category", func(o *CreateOptions) { o.BillItems = append(o.BillItems, BillItemOptions{}) }},
		{"total_value", func(o *CreateOptions) { o.BillItems[0].TotalValue = "" }},
		{"stock_item", func(o *CreateOptions) { o.BillItems[0].Unit = "Stock" }},
		{"stock_altering_quantity", func(o *CreateOptions) { o.BillItems[0].StockItemURL = freeagent.DefaultBaseURL + "/stock_item/42" }},
		{"data", func(o *CreateOptions) { o.Attachment = &BillAttachment{} }},
		{"5 MB", func(o *CreateOptions) { o.Attachment = &BillAttachment{Data: make([]byte, 5000001)} }},
		{"filename", func(o *CreateOptions) { o.Attachment = &BillAttachment{Data: []byte("x")} }},
		{"content type", func(o *CreateOptions) {
			o.Attachment = &BillAttachment{Data: []byte("x"), FileName: "x", ContentType: "text/plain"}
		}},
	} {
		t.Run(tc.want, func(t *testing.T) {
			opts := validBill()
			tc.change(&opts)
			if _, err := Create(t.Context(), testutil.NoRequests(t), opts); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
}

func TestBillItemLimitAndExTaxRefund(t *testing.T) {
	opts := validBill()
	item := opts.BillItems[0]
	item.TotalValue = ""
	item.TotalValueExTax = "-10.00"
	opts.BillItems = make([]BillItemOptions, 40)
	for i := range opts.BillItems {
		opts.BillItems[i] = item
	}
	if err := validateCreate(opts); err != nil {
		t.Fatal(err)
	}
}

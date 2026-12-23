package bills

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestUpdateMixedItems(t *testing.T) {
	const itemURL = freeagent.DefaultBaseURL + "/bill_items/"
	category := freeagent.DefaultBaseURL + "/categories/285"
	calls := 0
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != "PUT" || r.URL.String() != freeagent.DefaultBaseURL+"/bills/42" || r.Body == nil {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL)
		}
		defer r.Body.Close()
		var got map[string]any
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		want := map[string]any{"bill": map[string]any{"reference": "REF100", "comments": "", "is_paid_by_hire_purchase": false, "bill_items": []any{
			map[string]any{"url": itemURL + "1", "description": "Changed"},
			map[string]any{"url": itemURL + "2", "_destroy": float64(1)},
			map[string]any{"url": "", "category": category, "total_value_ex_tax": "200.00"},
		}}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %#v, want %#v", got, want)
		}
		return &http.Response{StatusCode: 200, Body: http.NoBody}, nil
	})}}
	err := Update(t.Context(), c, "42", UpdateOptions{Reference: new("REF100"), Comments: new(""), IsPaidByHirePurchase: new(false), BillItems: []UpdateBillItemOptions{
		{URL: itemURL + "1", Description: new("Changed")}, {URL: itemURL + "2", Destroy: 1}, {Category: &category, TotalValueExTax: new("200.00")},
	}})
	if err != nil || calls != 1 {
		t.Fatalf("got %v after %d requests", err, calls)
	}
}

func TestInvalidUpdateDoesNotSend(t *testing.T) {
	c := testutil.NoRequests(t)
	if err := Update(t.Context(), c, "0", UpdateOptions{Comments: new("")}); err == nil {
		t.Fatal("accepted invalid ID")
	}
	for _, opts := range []UpdateOptions{{}, {BillItems: []UpdateBillItemOptions{}}, {Reference: new(" ")}, {DueOn: new("bad")}, {PaymentReference: new("bad!")}, {Attachment: &BillAttachment{}}, {BillItems: make([]UpdateBillItemOptions, 41)}} {
		if err := Update(t.Context(), c, "1", opts); err == nil {
			t.Errorf("accepted %+v", opts)
		}
	}
	const u = freeagent.DefaultBaseURL + "/bill_items/1"
	for _, item := range []UpdateBillItemOptions{{}, {Destroy: 1}, {URL: " "}, {URL: u}, {URL: u, Destroy: 2}, {URL: u, Destroy: 1, Description: new("oops")}, {URL: u, Category: new("")}, {Category: new("category")}} {
		if err := Update(t.Context(), c, "1", UpdateOptions{BillItems: []UpdateBillItemOptions{item}}); err == nil {
			t.Errorf("accepted %+v", item)
		}
	}
}

func TestUpdatePreservesAPIError(t *testing.T) {
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		return &http.Response{StatusCode: 422, Body: http.NoBody}, nil
	})}}
	err := Update(t.Context(), c, "1", UpdateOptions{Comments: new("")})
	var apiErr *freeagent.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 422 {
		t.Fatalf("got %v", err)
	}
}

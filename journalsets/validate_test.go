package journalsets

import (
	"testing"

	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestInvalidIDsAndFilters(t *testing.T) {
	c := testutil.NoRequests(t)
	for _, id := range []string{"", "0", "-1", "opening_balances", "1/2"} {
		if _, err := Get(t.Context(), c, id); err == nil {
			t.Errorf("Get accepted %q", id)
		}
		if err := Update(t.Context(), c, id, UpdateOptions{Tag: new("tag")}); err == nil {
			t.Errorf("Update accepted %q", id)
		}
		if err := Delete(t.Context(), c, id); err == nil {
			t.Errorf("Delete accepted %q", id)
		}
	}
	for _, opts := range []ListOptions{{FromDate: "2026-02-29"}, {ToDate: "bad"}, {FromDate: "2025-02-01", ToDate: "2025-01-31"}} {
		if _, err := List(t.Context(), c, opts); err == nil {
			t.Errorf("accepted %+v", opts)
		}
	}
}

func TestInvalidCreate(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*CreateOptions)
	}{
		{"missing date", func(o *CreateOptions) { o.DatedOn = "" }},
		{"blank description", func(o *CreateOptions) { o.Description = " " }},
		{"empty", func(o *CreateOptions) { o.JournalEntries = nil }},
		{"existing entry", func(o *CreateOptions) { o.JournalEntries[0].URL = entryURL }},
		{"delete", func(o *CreateOptions) { o.JournalEntries[0].Destroy = true }},
		{"opening contact", func(o *CreateOptions) { o.JournalEntries[0].ContactURL = "/v2/contacts/1" }},
		{"missing category", func(o *CreateOptions) { o.JournalEntries[0].CategoryURL = "" }},
		{"missing amount", func(o *CreateOptions) { o.JournalEntries[0].DebitValue = "" }},
		{"fraction", func(o *CreateOptions) { o.JournalEntries[0].DebitValue = "1/10" }},
		{"exponent", func(o *CreateOptions) { o.JournalEntries[0].DebitValue = "1e-1" }},
		{"unbalanced", func(o *CreateOptions) { o.JournalEntries[0].DebitValue = "0.100000000000000001" }},
		{"missing stock quantity", func(o *CreateOptions) { o.JournalEntries[0].StockItemURL = "/v2/stock_items/1" }},
		{"missing stock item", func(o *CreateOptions) { o.JournalEntries[0].StockAlteringQuantity = new(0) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := validSet()
			tc.change(&opts)
			if _, err := Create(t.Context(), testutil.NoRequests(t), opts); err == nil {
				t.Error("accepted invalid set")
			}
		})
	}
}

func TestInvalidUpdate(t *testing.T) {
	c := testutil.NoRequests(t)
	for _, opts := range []UpdateOptions{{}, {DatedOn: new("bad")}, {Description: new(" ")}} {
		if err := Update(t.Context(), c, "7", opts); err == nil {
			t.Errorf("accepted %+v", opts)
		}
	}
	for _, item := range []EntryOptions{
		{Destroy: true},
		{URL: entryURL, Destroy: true, DebitValue: "1"},
		{URL: entryURL},
		{URL: " ", CategoryURL: category},
		{URL: entryURL, DebitValue: "bad"},
		{DebitValue: "1"},
	} {
		if err := Update(t.Context(), c, "7", UpdateOptions{JournalEntries: []EntryOptions{item}}); err == nil {
			t.Errorf("accepted %+v", item)
		}
	}
}

func TestPartialUpdate(t *testing.T) {
	opts := UpdateOptions{DatedOn: new("2024-02-29"), JournalEntries: []EntryOptions{{URL: entryURL, CategoryURL: category}}}
	if err := validateUpdate(opts); err != nil {
		t.Fatal(err)
	}
}

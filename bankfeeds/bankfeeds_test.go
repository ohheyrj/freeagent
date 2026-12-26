package bankfeeds

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestGet(t *testing.T) {
	c := testutil.MockSingleGET(t, "/bank_feeds/7", `{"bank_feed":{
 "url":"https://api.freeagent.com/v2/bank_feeds/7",
 "bank_account":"https://api.freeagent.com/v2/bank_accounts/22",
 "state":"enabled","feed_type":"api","bank_service_name":"Mettle",
 "created_at":"2020-11-17T09:50:02.000Z","updated_at":"2020-12-01T10:00:00.000Z",
 "sca_expires_at":"2021-01-01T01:01:01.000Z"}}`)
	got, err := Get(t.Context(), c, "7")
	if err != nil {
		t.Fatal(err)
	}
	want := Feed{
		URL:         "https://api.freeagent.com/v2/bank_feeds/7",
		BankAccount: "https://api.freeagent.com/v2/bank_accounts/22",
		State:       "enabled", FeedType: "api", BankServiceName: "Mettle",
		CreatedAt: "2020-11-17T09:50:02.000Z", UpdatedAt: "2020-12-01T10:00:00.000Z",
		SCAExpiresAt: "2021-01-01T01:01:01.000Z",
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if id, err := got.ID(); err != nil || id != "7" {
		t.Errorf("ID() = %q, %v; want 7", id, err)
	}
}

func TestFeedIDInvalid(t *testing.T) {
	for _, url := range []string{"", "/bank_feeds/0", "/bank_feeds/invalid", "%zz"} {
		if _, err := (Feed{URL: url}).ID(); err == nil {
			t.Errorf("accepted invalid feed URL %q", url)
		}
	}
}

func TestGetErrors(t *testing.T) {
	testutil.CheckGETByIDErrors(t, Get, "/bank_feeds", "bank_feed")
	if _, err := Get(t.Context(), testutil.NoRequests(t), "0"); err == nil {
		t.Error("accepted zero feed ID")
	}
}

func TestListPaginates(t *testing.T) {
	var rows []string
	for i := 1; i <= 100; i++ {
		rows = append(rows, fmt.Sprintf(`{"url":"/bank_feeds/%d"}`, i))
	}
	pages := []string{
		`{"bank_feeds":[` + strings.Join(rows, ",") + `]}`,
		`{"bank_feeds":[{"url":"/bank_feeds/101","feed_type":"open_banking"}]}`,
	}
	calls := 0
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		want := fmt.Sprintf("%s/bank_feeds?page=%d&per_page=100", freeagent.DefaultBaseURL, calls)
		if calls > len(pages) || r.Method != http.MethodGet || r.URL.String() != want || r.Body != nil {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"X-Total-Count": {"101"}}, Body: io.NopCloser(strings.NewReader(pages[calls-1]))}, nil
	})}}
	feeds, err := List(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	if len(feeds) != 101 {
		t.Fatalf("got %d feeds, want 101", len(feeds))
	}
	if feeds[0].URL != "/bank_feeds/1" || feeds[100] != (Feed{URL: "/bank_feeds/101", FeedType: "open_banking"}) {
		t.Errorf("unexpected first and last feeds: %+v, %+v", feeds[0], feeds[100])
	}
}

func TestListEmpty(t *testing.T) {
	c := testutil.MockSingleGET(t, "/bank_feeds?page=1&per_page=100", `{"bank_feeds":[]}`)
	if feeds, err := List(t.Context(), c); err != nil || len(feeds) != 0 {
		t.Errorf("empty list: %+v, %v", feeds, err)
	}
}

func TestListErrors(t *testing.T) {
	testutil.CheckGETErrors(t, List, "/bank_feeds?page=1&per_page=100", "bank_feeds")
}

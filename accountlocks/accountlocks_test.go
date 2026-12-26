package accountlocks

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestList(t *testing.T) {
	c := testutil.MockSingleGET(t, "/account_locks", `{
  "account_locks": [
   {"locked_to_date":"2024-03-31","user_lock":true,"locked_by_description":"Sam","locked_by_url":"/users/1"},
   {"locked_to_date":"2023-12-31","locked_by_description":"Accounting Year End"}
  ],
  "earliest_lock_date":"2024-01-01","latest_lock_date":"2024-12-31"
 }`)
	got, err := List(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	want := ListResult{
		Locks: []Lock{
			{LockedToDate: "2024-03-31", UserLock: true, LockedByDescription: "Sam", LockedByURL: "/users/1"},
			{LockedToDate: "2023-12-31", LockedByDescription: "Accounting Year End"},
		},
		EarliestLockDate: "2024-01-01", LatestLockDate: "2024-12-31",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListEmpty(t *testing.T) {
	c := testutil.MockSingleGET(t, "/account_locks", `{"account_locks":[]}`)
	got, err := List(t.Context(), c)
	if err != nil || got.Locks == nil || len(got.Locks) != 0 || got.EarliestLockDate != "" || got.LatestLockDate != "" {
		t.Fatalf("empty list: %+v, %v", got, err)
	}
}

func TestListErrors(t *testing.T) {
	testutil.CheckGETErrors(t, List, "/account_locks", "account_locks")
}

func TestSetInvalidDate(t *testing.T) {
	for _, date := range []string{"", "2023-02-29", "31/03/2024"} {
		if err := Set(t.Context(), testutil.NoRequests(t), date); err == nil {
			t.Errorf("accepted invalid date %q", date)
		}
	}
}

func TestSetAndDelete(t *testing.T) {
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		for _, status := range []int{http.StatusNoContent, http.StatusForbidden} {
			t.Run(method+"/"+http.StatusText(status), func(t *testing.T) {
				calls := 0
				c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
					calls++
					if r.Method != method || r.URL.String() != freeagent.DefaultBaseURL+"/account_locks" {
						t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
					}
					if method == http.MethodPut {
						if r.Body == nil {
							t.Fatal("missing PUT body")
						}
						body, err := io.ReadAll(r.Body)
						if err != nil {
							t.Fatal(err)
						}
						var got map[string]map[string]string
						if err := json.Unmarshal(body, &got); err != nil {
							t.Fatal(err)
						}
						want := map[string]map[string]string{"account_lock": {"locked_to_date": "2024-02-29"}}
						if !reflect.DeepEqual(got, want) {
							t.Errorf("PUT body = %s, want %v", body, want)
						}
					} else if r.Body != nil {
						t.Error("unexpected DELETE body")
					}
					return &http.Response{StatusCode: status, Body: http.NoBody}, nil
				})}}
				var err error
				if method == http.MethodPut {
					err = Set(t.Context(), c, "2024-02-29")
				} else {
					err = Delete(t.Context(), c)
				}
				if calls != 1 {
					t.Errorf("made %d requests, want 1", calls)
				}
				if status == http.StatusNoContent {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				var apiErr *freeagent.APIError
				if !errors.As(err, &apiErr) || apiErr.StatusCode != status || apiErr.Method != method {
					t.Errorf("expected %s HTTP %d APIError, got %v", method, status, err)
				}
			})
		}
	}
}

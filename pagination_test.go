package freeagent

import (
	"math"
	"net/http"
	"slices"
	"strconv"
	"testing"
)

func TestPaginate(t *testing.T) {
	for _, tc := range []struct {
		name, total string
		want        []int
	}{
		{"missing count", "", []int{1}},
		{"invalid count", "unknown", []int{1}},
		{"negative count", "-1", []int{1}},
		{"zero count", "0", []int{1}},
		{"overflowing count", "18446744073709551616", []int{1}},
		{"exact page", "100", []int{1}},
		{"two pages", "200", []int{1, 2}},
		{"partial last page", "201", []int{1, 2, 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			c := &Client{HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				if calls > len(tc.want) {
					t.Fatal("unexpected extra page request")
				}
				page := strconv.Itoa(calls)
				if r.Method != "GET" || r.URL.String() != DefaultBaseURL+"/items?page="+page+"&per_page=100&view=active" || r.Header.Get("X-Api-Version") != "test" {
					t.Fatalf("unexpected page request: %s %s", r.Method, r.URL)
				}
				res := response(200, `{"items":[`+page+`],"metadata":{"page":`+page+`}}`)
				if tc.total != "" {
					res.Header.Set("X-Total-Count", tc.total)
				}
				return res, nil
			})}}
			got, err := Paginate[int](t.Context(), c, "/items?view=active&page=9&per_page=2", "items", map[string]string{"X-Api-Version": "test"})
			if err != nil || !slices.Equal(got, tc.want) {
				t.Errorf("got %v, %v; want %v", got, err, tc.want)
			}
		})
	}
}

func TestPaginateStopsAtEmptyPage(t *testing.T) {
	for _, emptyPage := range []int{1, 2} {
		calls := 0
		c := &Client{HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			calls++
			if calls > emptyPage {
				t.Fatal("requested another page after an empty page")
			}
			body := `{"items":[1]}`
			if calls == emptyPage {
				body = `{"items":[]}`
			}
			res := response(200, body)
			res.Header.Set("X-Total-Count", strconv.Itoa(math.MaxInt))
			return res, nil
		})}}
		got, err := Paginate[int](t.Context(), c, "/items", "items")
		if err != nil || calls != emptyPage || len(got) != emptyPage-1 {
			t.Errorf("empty page %d: got %v, %v after %d requests", emptyPage, got, err, calls)
		}
	}
}

func TestPaginateErrors(t *testing.T) {
	for _, tc := range []struct {
		name, path       string
		failPage, status int
	}{
		{"invalid URL", "/%zz", 0, 0}, {"first request", "/items", 1, 500}, {"first response", "/items", 1, 200}, {"second request", "/items", 2, 500}, {"second response", "/items", 2, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			c := &Client{HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				if calls == tc.failPage {
					return response(tc.status, "{"), nil
				}
				res := response(200, `{"items":[1]}`)
				res.Header.Set("X-Total-Count", "101")
				return res, nil
			})}}
			got, err := Paginate[int](t.Context(), c, tc.path, "items")
			if err == nil || got != nil || calls != tc.failPage {
				t.Errorf("got %v, %v after %d calls; expected no partial results and an error", got, err, calls)
			}
		})
	}
}

func TestPaginateRequiresCollectionOnEveryPage(t *testing.T) {
	for _, badPage := range []int{1, 2} {
		for _, body := range []string{"", `{}`, `{"items":null}`, `{"items":{}}`, `{"items":[1,"bad"]}`} {
			calls := 0
			c := &Client{HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				if calls == badPage {
					return response(200, body), nil
				}
				res := response(200, `{"items":[1]}`)
				res.Header.Set("X-Total-Count", "101")
				return res, nil
			})}}
			got, err := Paginate[int](t.Context(), c, "/items", "items")
			if err == nil || got != nil || calls != badPage {
				t.Errorf("page %d body %q: got %v, %v after %d requests", badPage, body, got, err, calls)
			}
		}
	}
}

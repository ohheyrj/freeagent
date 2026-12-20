package freeagent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

// Paginate reads the array named by jsonKey from a FreeAgent collection at basePath. It
// requests 100 items per page and uses X-Total-Count to determine how many pages to fetch.
// A missing, invalid or non-positive count returns only the first page. Pagination
// stops at the first empty page. Extra headers are sent on every page request.
// The context covers all pages. On cancellation, no partial results are returned.
func Paginate[T any](ctx context.Context, c *Client, basePath, jsonKey string, extraHeaders ...map[string]string) ([]T, error) {
	const perPage = 100

	u, err := url.Parse(basePath)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("per_page", strconv.Itoa(perPage))
	q.Set("page", "1")
	u.RawQuery = q.Encode()

	res, body, err := c.DoRequest(ctx, http.MethodGet, u.String(), nil, extraHeaders...)
	if err != nil {
		return nil, err
	}

	var first map[string][]T
	if err := json.Unmarshal(body, &first); err != nil {
		return nil, err
	}

	// Grow from actual results rather than allocating based on a server-supplied count.
	all := first[jsonKey]
	total, err := strconv.Atoi(res.Header.Get("X-Total-Count"))
	if err != nil || total <= perPage || len(all) == 0 {
		return all, nil
	}

	pages := 1 + (total-1)/perPage
	for p := 2; p <= pages; p++ {
		q.Set("page", strconv.Itoa(p))
		u.RawQuery = q.Encode()

		var pageN map[string][]T
		if err := c.APIRequest(ctx, http.MethodGet, u.String(), nil, &pageN, extraHeaders...); err != nil {
			return nil, err
		}
		if len(pageN[jsonKey]) == 0 {
			break
		}
		all = append(all, pageN[jsonKey]...)
	}
	return all, nil
}

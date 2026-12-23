package freeagent

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	envelope "github.com/ohheyrj/go-freeagent/internal/response"
)

// Paginate reads the array named by jsonKey from a FreeAgent collection at basePath. It
// requests 100 items per page and uses X-Total-Count to determine how many pages to fetch.
// A missing, invalid or non-positive count returns only the first page. Pagination
// stops at the first empty array. Extra headers are sent on every page request.
// A missing, null or malformed collection is an error. On any error, including
// context cancellation, no partial results are returned.
func Paginate[T any](ctx context.Context, c *Client, basePath, jsonKey string, extraHeaders ...map[string]string) ([]T, error) {
	const perPage = 100
	u, err := url.Parse(basePath)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("per_page", strconv.Itoa(perPage))
	var all []T
	pages := 1
	for page := 1; page <= pages; page++ {
		q.Set("page", strconv.Itoa(page))
		u.RawQuery = q.Encode()
		res, body, err := c.DoRequest(ctx, http.MethodGet, u.String(), nil, extraHeaders...)
		if err != nil {
			return nil, err
		}
		items, err := envelope.Decode[[]T](body, jsonKey)
		if err != nil {
			return nil, fmt.Errorf("page %d: %w", page, err)
		}
		if page == 1 {
			all = items
			// Never preallocate from a server-supplied count.
			if total, err := strconv.Atoi(res.Header.Get("X-Total-Count")); err == nil && total > perPage {
				pages = 1 + (total-1)/perPage
			}
		} else {
			all = append(all, items...)
		}
		if len(items) == 0 {
			break
		}
	}
	return all, nil
}

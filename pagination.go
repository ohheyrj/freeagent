package freeagent

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

// Paginate reads the array named by jsonKey from a FreeAgent collection at basePath. It
// requests 100 items per page and uses X-Total-Count to determine how many pages to fetch.
// If the header is missing or invalid, it returns the first page. Extra headers are sent
// on every page request.
func Paginate[T any](c *Client, basePath, jsonKey string, extraHeaders ...map[string]string) ([]T, error) {
	const perPage = 100

	u, err := url.Parse(basePath)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("per_page", strconv.Itoa(perPage))
	q.Set("page", "1")
	u.RawQuery = q.Encode()

	res, body, err := c.DoRequest(http.MethodGet, u.String(), nil, extraHeaders...)
	if err != nil {
		return nil, err
	}

	var first map[string][]T
	if err := json.Unmarshal(body, &first); err != nil {
		return nil, err
	}

	total, _ := strconv.Atoi(res.Header.Get("X-Total-Count"))
	if total == 0 {
		return first[jsonKey], nil
	}

	all := make([]T, 0, total)
	all = append(all, first[jsonKey]...)

	pages := (total + perPage - 1) / perPage
	for p := 2; p <= pages; p++ {
		q.Set("page", strconv.Itoa(p))
		u.RawQuery = q.Encode()

		var pageN map[string][]T
		if err := c.APIRequest(http.MethodGet, u.String(), nil, &pageN, extraHeaders...); err != nil {
			return nil, err
		}
		all = append(all, pageN[jsonKey]...)
	}
	return all, nil
}

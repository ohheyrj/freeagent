package freeagent

import (
	"fmt"
	"net/http"
)

// APIError describes a non-success HTTP response from the API or OAuth endpoint.
// Use errors.As to inspect it through resource-specific wrappers. URL and Body
// can contain private data and are intentionally omitted from Error().
type APIError struct {
	StatusCode int
	Method     string
	URL        string
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("freeagent: api error %d %s (%s)", e.StatusCode, http.StatusText(e.StatusCode), e.Method)
}

func newAPIError(res *http.Response, body []byte) *APIError {
	return &APIError{StatusCode: res.StatusCode, Method: res.Request.Method, URL: res.Request.URL.String(), Body: string(body)}
}

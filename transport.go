package freeagent

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

func originPort(u *url.URL) string {
	if port := u.Port(); port != "" {
		return port
	}
	if u.Scheme == "https" {
		return "443"
	}
	return "80"
}

// Check every hop, including redirects followed by a caller-supplied HTTP client.
// Attachment downloads use the original transport without SDK credentials.
type originTransport struct {
	base *url.URL
	next http.RoundTripper
}

func (t originTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	u := req.URL
	if u.User != nil || u.Scheme != t.base.Scheme || !strings.EqualFold(u.Hostname(), t.base.Hostname()) || originPort(u) != originPort(t.base) {
		const reason = "authenticated request must use the configured API origin without user information"
		if req.Body != nil {
			if err := req.Body.Close(); err != nil {
				return nil, fmt.Errorf("%s; close rejected request: %w", reason, err)
			}
		}
		return nil, errors.New(reason)
	}
	return t.next.RoundTrip(req)
}

func (c *Client) doAuthenticated(req *http.Request) (*http.Response, error) {
	base, err := url.Parse(c.ResourceURL("/"))
	if err != nil {
		return nil, err
	}
	client := *c.HTTPClient
	next := client.Transport
	if next == nil {
		next = http.DefaultTransport
	}
	client.Transport = originTransport{base: base, next: next}
	res, err := client.Do(req)
	if err == nil && res.Request == nil {
		res.Request = req
	}
	return res, err
}

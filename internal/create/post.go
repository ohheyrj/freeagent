// Package create handles single-resource creation responses.
package create

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/ohheyrj/freeagent"
)

// Post returns the created resource, using Location only when its URL is absent.
func Post[T any](ctx context.Context, c *freeagent.Client, endpoint, key string, payload any) (T, error) {
	var zero T
	resp, body, err := c.DoRequest(ctx, http.MethodPost, endpoint, payload)
	if err != nil {
		return zero, fmt.Errorf("create %s: %w", key, err)
	}
	result, err := decode[T](body, key, strings.TrimSpace(resp.Header.Get("Location")))
	if err != nil {
		name := strings.TrimPrefix(key, "bank_transaction_")
		return zero, fmt.Errorf("decode created %s: %w; check FreeAgent before retrying", name, err)
	}
	return result, nil
}

func decode[T any](body []byte, key, location string) (T, error) {
	var result T
	var envelope map[string]json.RawMessage
	if len(bytes.TrimSpace(body)) != 0 {
		if err := json.Unmarshal(body, &envelope); err != nil {
			return result, err
		}
	}
	// Keep field values as raw JSON so numbers retain their original precision.
	fields := make(map[string]json.RawMessage)
	if raw := envelope[key]; raw != nil && string(raw) != "null" {
		if err := json.Unmarshal(raw, &fields); err != nil {
			return result, err
		}
	}
	var url string
	if raw, ok := fields["url"]; ok {
		if err := json.Unmarshal(raw, &url); err != nil {
			return result, err
		}
	}
	if strings.TrimSpace(url) == "" {
		if location != "" {
			fields["url"], _ = json.Marshal(location)
		} else if len(fields) == 0 || (len(fields) == 1 && fields["url"] != nil) {
			return result, fmt.Errorf("missing %s in creation response", key)
		}
	}
	data, err := json.Marshal(fields)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(data, &result)
	return result, err
}

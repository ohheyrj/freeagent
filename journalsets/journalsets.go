package journalsets

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/create"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

const endpoint = "/journal_sets"

// List returns journal sets with automatic pagination. Pass ListOptions{} for all sets.
func List(ctx context.Context, c *freeagent.Client, opts ListOptions) ([]Set, error) {
	q := url.Values{}
	if opts.FromDate != "" {
		if err := checkDate("from_date", opts.FromDate); err != nil {
			return nil, err
		}
		q.Set("from_date", opts.FromDate)
	}
	if opts.ToDate != "" {
		if err := checkDate("to_date", opts.ToDate); err != nil {
			return nil, err
		}
		if opts.FromDate > opts.ToDate {
			return nil, fmt.Errorf("from_date must not follow to_date")
		}
		q.Set("to_date", opts.ToDate)
	}
	if opts.UpdatedSince != "" {
		q.Set("updated_since", opts.UpdatedSince)
	}
	if opts.Tag != "" {
		q.Set("tag", opts.Tag)
	}
	path := endpoint
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	return freeagent.Paginate[Set](ctx, c, path, "journal_sets")
}

// Get returns a single journal set by its internal numeric ID.
func Get(ctx context.Context, c *freeagent.Client, id string) (Set, error) {
	if err := validate.ID("journal set", id); err != nil {
		return Set{}, err
	}
	return response.Get[Set](ctx, c, endpoint+"/"+id, "journal_set")
}

// GetOpeningBalances returns the opening journal entries and bank and stock balances.
func GetOpeningBalances(ctx context.Context, c *freeagent.Client) (Set, error) {
	return response.Get[Set](ctx, c, endpoint+"/opening_balances", "journal_set")
}

// Create posts a balanced journal set. A response with only a Location header
// returns a set containing only its URL.
func Create(ctx context.Context, c *freeagent.Client, opts CreateOptions) (Set, error) {
	if err := validateCreate(opts); err != nil {
		return Set{}, err
	}
	return create.Post[Set](ctx, c, endpoint, "journal_set", map[string]CreateOptions{"journal_set": opts})
}

// Update changes a journal set by internal numeric ID. FreeAgent validates the
// final balance, including unchanged entries. No additional GET is made.
func Update(ctx context.Context, c *freeagent.Client, id string, opts UpdateOptions) error {
	if err := validate.ID("journal set", id); err != nil {
		return err
	}
	if err := validateUpdate(opts); err != nil {
		return err
	}
	payload := map[string]UpdateOptions{"journal_set": opts}
	if err := c.APIRequest(ctx, http.MethodPut, endpoint+"/"+id, payload, nil); err != nil {
		return fmt.Errorf("update journal set: %w", err)
	}
	return nil
}

// Delete removes a journal set and its entries by internal numeric set ID.
func Delete(ctx context.Context, c *freeagent.Client, id string) error {
	if err := validate.ID("journal set", id); err != nil {
		return err
	}
	if err := c.APIRequest(ctx, http.MethodDelete, endpoint+"/"+id, nil, nil); err != nil {
		return fmt.Errorf("delete journal set: %w", err)
	}
	return nil
}

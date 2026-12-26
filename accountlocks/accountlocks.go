package accountlocks

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// List returns all account locks and the permitted date range for the user lock.
// If EarliestLockDate is empty, a user lock cannot be set.
func List(ctx context.Context, c *freeagent.Client) (ListResult, error) {
	var result ListResult
	if err := c.APIRequest(ctx, http.MethodGet, endpoint.AccountLocks, nil, &result); err != nil {
		return ListResult{}, fmt.Errorf("list account locks: %w", err)
	}
	if result.Locks == nil {
		return ListResult{}, fmt.Errorf("missing account locks in response")
	}
	return result, nil
}

// Set creates or updates the user lock through lockedToDate (YYYY-MM-DD).
// FreeAgent checks the permitted date range; Set does not call List first.
func Set(ctx context.Context, c *freeagent.Client, lockedToDate string) error {
	if err := validate.Date("locked_to_date", lockedToDate); err != nil {
		return err
	}
	payload := map[string]map[string]string{
		"account_lock": {
			"locked_to_date": lockedToDate,
		},
	}

	if err := c.APIRequest(ctx, http.MethodPut, endpoint.AccountLocks, payload, nil); err != nil {
		return fmt.Errorf("set account lock: %w", err)
	}
	return nil
}

// Delete removes the user lock without affecting other account locks.
func Delete(ctx context.Context, c *freeagent.Client) error {
	if err := c.APIRequest(ctx, http.MethodDelete, endpoint.AccountLocks, nil, nil); err != nil {
		return fmt.Errorf("delete account lock: %w", err)
	}
	return nil
}

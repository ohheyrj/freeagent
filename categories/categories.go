package categories

import (
	"context"
	"fmt"
	"net/http"
	"regexp"

	"github.com/ohheyrj/go-freeagent"
)

const endpoint = "/categories"

var validNominalCode = regexp.MustCompile(`^[0-9]+(-[0-9]+)?$`)

// List fetches the company's accounting categories in a single
// grouped response. Pass zero-value options for the default list.
func List(ctx context.Context, c *freeagent.Client, opts ListOptions) (ListResult, error) {
	endpoint := "/categories"
	if opts.IncludeSubAccounts {
		endpoint += "?sub_accounts=true"
	}

	var result ListResult
	if err := c.APIRequest(ctx, http.MethodGet, endpoint, nil, &result); err != nil {
		return ListResult{}, err
	}
	if result.Income == nil && result.AdminExpenses == nil && result.General == nil && result.CostOfSales == nil {
		return ListResult{}, fmt.Errorf("missing category groups in response")
	}
	return result, nil
}

// Delete removes an empty, user-created category by its nominal code.
func Delete(ctx context.Context, c *freeagent.Client, nominalCode string) error {
	if !validNominalCode.MatchString(nominalCode) {
		return fmt.Errorf("invalid nominal code %q", nominalCode)
	}

	if err := c.APIRequest(ctx, http.MethodDelete, endpoint+"/"+nominalCode, nil, nil); err != nil {
		return fmt.Errorf("delete category: %w", err)
	}
	return nil
}

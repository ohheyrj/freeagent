package categories

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ohheyrj/go-freeagent"
)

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

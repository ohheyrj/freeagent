package categories

import (
	"context"
	"net/http"

	"github.com/ohheyrj/freeagent"
)

// List fetches the company's accounting categories in a single
// grouped response. Pass zero-value options for the default list.
func List(ctx context.Context, c *freeagent.Client, opts ListOptions) (CategoryList, error) {
	endpoint := "/categories"
	if opts.IncludeSubAccounts {
		endpoint += "?sub_accounts=true"
	}

	var result CategoryList
	if err := c.APIRequest(ctx, http.MethodGet, endpoint, nil, &result); err != nil {
		return CategoryList{}, err
	}
	return result, nil
}

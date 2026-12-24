package categories

import (
	"context"
	"fmt"
	"net/http"
	"regexp"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
)

var validNominalCode = regexp.MustCompile(`^[0-9]+(-[0-9]+)?$`)

// List fetches the company's accounting categories in a single
// grouped response. Pass zero-value options for the default list.
func List(ctx context.Context, c *freeagent.Client, opts ListOptions) (ListResult, error) {
	path := endpoint.Categories
	if opts.IncludeSubAccounts {
		path += "?sub_accounts=true"
	}

	var result ListResult
	if err := c.APIRequest(ctx, http.MethodGet, path, nil, &result); err != nil {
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

	if err := c.APIRequest(ctx, http.MethodDelete, endpoint.Categories+"/"+nominalCode, nil, nil); err != nil {
		return fmt.Errorf("delete category: %w", err)
	}
	return nil
}

// Get fetches a category by its nominal code, including any subaccount suffix.
func Get(ctx context.Context, c *freeagent.Client, nominalCode string) (Category, error) {
	if !validNominalCode.MatchString(nominalCode) {
		return Category{}, fmt.Errorf("invalid nominal code %q", nominalCode)
	}

	path := endpoint.Categories + "/" + nominalCode

	var result map[string]*Category
	if err := c.APIRequest(ctx, http.MethodGet, path, nil, &result); err != nil {
		return Category{}, fmt.Errorf("get category: %w", err)
	}

	for _, key := range []string{
		"income_categories",
		"admin_expenses_categories",
		"cost_of_sales_categories",
		"general_categories",
	} {
		if category := result[key]; category != nil {
			return *category, nil
		}
	}

	return Category{}, fmt.Errorf("missing category in response")
}

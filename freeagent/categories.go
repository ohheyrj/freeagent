package freeagent

import "net/http"

// Category describes a company's accounting category. NominalCode is a string
// to preserve leading zeros and subaccount suffixes. AllowableForTax is nil
// when FreeAgent does not provide it.
type Category struct {
	URL              string `json:"url"`
	Description      string `json:"description"`
	NominalCode      string `json:"nominal_code"`
	AllowableForTax  *bool  `json:"allowable_for_tax"`
	TaxReportingName string `json:"tax_reporting_name"`
	AutoSalesTaxRate string `json:"auto_sales_tax_rate"`
}

// CategoryList holds the four groups of categories returned by FreeAgent.
type CategoryList struct {
	AdminExpenses []Category `json:"admin_expenses_categories"`
	CostOfSales   []Category `json:"cost_of_sales_categories"`
	Income        []Category `json:"income_categories"`
	General       []Category `json:"general_categories"`
}

// ListCategoriesOptions controls whether the category list includes subaccounts.
type ListCategoriesOptions struct {
	// IncludeSubAccounts replaces parent accounts with their subaccounts where available.
	IncludeSubAccounts bool
}

// ListCategories fetches the company's accounting categories in a single
// grouped response. Pass zero-value options for the default list.
func (c *Client) ListCategories(opts ListCategoriesOptions) (CategoryList, error) {
	endpoint := "/categories"
	if opts.IncludeSubAccounts {
		endpoint += "?sub_accounts=true"
	}

	var result CategoryList
	if err := c.APIRequest(http.MethodGet, endpoint, nil, &result); err != nil {
		return CategoryList{}, err
	}
	return result, nil
}

package freeagent

import "net/http"

type Category struct {
	URL              string `json:"url"`
	Description      string `json:"description"`
	NominalCode      string `json:"nominal_code"`
	AllowableForTax  *bool  `json:"allowable_for_tax"`
	TaxReportingName string `json:"tax_reporting_name"`
	AutoSalesTaxRate string `json:"auto_sales_tax_rate"`
}

type CategoryList struct {
	AdminExpenses []Category `json:"admin_expenses_categories"`
	CostOfSales   []Category `json:"cost_of_sales_categories"`
	Income        []Category `json:"income_categories"`
	General       []Category `json:"general_categories"`
}

type ListCategoriesOptions struct {
	// IncludeSubAccounts replaces parent accounts with their subaccounts where available.
	IncludeSubAccounts bool
}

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

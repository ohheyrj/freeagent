package freeagent

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// AccountingPeriod is the start and end date of a set of annual accounts.
type AccountingPeriod struct {
	StartsOn string `json:"starts_on"`
	EndsOn   string `json:"ends_on"`
}

// CompanyInformation contains the authenticated company's basic details,
// annual accounting periods, and tax registration settings.
type CompanyInformation struct {
	URL                        string             `json:"url"`
	ID                         string             `json:"id"`
	Name                       string             `json:"name"`
	Subdomain                  string             `json:"subdomain"`
	Type                       string             `json:"type"`
	Currency                   string             `json:"currency"`
	MileageUnits               string             `json:"mileage_units"`
	CompanyStartDate           string             `json:"company_start_date"`
	FreeagentStartDate         string             `json:"freeagent_start_date"`
	FirstAccountingYearEnd     string             `json:"first_accounting_year_end"`
	AnnualAccountingPeriods    []AccountingPeriod `json:"annual_accounting_periods"`
	CompanyRegistrationNumber  string             `json:"company_registration_number"`
	SalesTaxRegistrationStatus string             `json:"sales_tax_registration_status"`
	SalesTaxRegistrationNumber string             `json:"sales_tax_registration_number"`
	CisEnabled                 bool               `json:"cis_enabled"`
	CisSubcontractor           bool               `json:"cis_subcontractor"`
	CisContractor              bool               `json:"cis_contractor"`
}

// UnmarshalJSON accepts both integer and quoted company IDs while keeping
// the public ID field a string. json.Number preserves every digit.
func (c *CompanyInformation) UnmarshalJSON(data []byte) error {
	type company CompanyInformation
	aux := struct {
		*company
		ID json.Number `json:"id"`
	}{company: (*company)(c)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if aux.ID != "" {
		c.ID = aux.ID.String()
	}
	return nil
}

// TaxTimelineItem describes an upcoming filing, payment, or other deadline.
// AmountDue preserves the signed decimal amount and is nil when no amount is provided.
type TaxTimelineItem struct {
	Description string       `json:"description"`
	Nature      string       `json:"nature"`
	DatedOn     string       `json:"dated_on"`
	AmountDue   *json.Number `json:"amount_due"`
	IsPersonal  bool         `json:"is_personal"`
}

// GetCompanyInfo fetches basic information about the authenticated company.
func (c *Client) GetCompanyInfo() (CompanyInformation, error) {
	var result struct {
		CompanyInformation CompanyInformation `json:"company"`
	}
	endpoint := "/company"
	if err := c.APIRequest(http.MethodGet, endpoint, nil, &result); err != nil {
		return CompanyInformation{}, fmt.Errorf("fetch company: %w", err)
	}
	return result.CompanyInformation, nil
}

// ListBusinessCategories returns the names FreeAgent accepts for a company's
// business category. These are not accounting categories.
func (c *Client) ListBusinessCategories() ([]string, error) {
	var result struct {
		Categories []string `json:"business_categories"`
	}
	endpoint := "/company/business_categories"
	if err := c.APIRequest(http.MethodGet, endpoint, nil, &result); err != nil {
		return nil, fmt.Errorf("fetch categories: %w", err)
	}
	return result.Categories, nil
}

// GetTaxTimeline fetches upcoming deadlines and payments. It requires
// FreeAgent's Tax, Accounting and Users access level.
func (c *Client) GetTaxTimeline() ([]TaxTimelineItem, error) {
	var result struct {
		TaxTimeline []TaxTimelineItem `json:"timeline_items"`
	}
	endpoint := "/company/tax_timeline"
	if err := c.APIRequest(http.MethodGet, endpoint, nil, &result); err != nil {
		return nil, fmt.Errorf("fetch tax timeline: %w", err)
	}
	return result.TaxTimeline, nil
}

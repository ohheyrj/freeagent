package company

import "encoding/json"

// AccountingPeriod is the start and end date of a set of annual accounts.
type AccountingPeriod struct {
	StartsOn string `json:"starts_on"`
	EndsOn   string `json:"ends_on"`
}

// Info contains the authenticated company's basic details,
// annual accounting periods, and tax registration settings.
type Info struct {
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
// the public ID field a string. [json.Number] preserves every digit.
func (c *Info) UnmarshalJSON(data []byte) error {
	type company Info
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

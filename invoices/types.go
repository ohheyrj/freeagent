package invoices

import "encoding/json"

// Invoice describes a FreeAgent invoice. Dates use YYYY-MM-DD; CreatedAt and
// UpdatedAt are UTC timestamps. Monetary values are decimal strings.
type Invoice struct {
	URL        string `json:"url"`
	Reference  string `json:"reference"`
	Status     string `json:"status"`
	LongStatus string `json:"long_status,omitempty"`

	// Associated resources
	ContactURL          string `json:"contact"`
	ProjectURL          string `json:"project"`
	PropertyURL         string `json:"property,omitempty"`
	BankAccountURL      string `json:"bank_account,omitempty"`
	RecurringInvoiceURL string `json:"recurring_invoice,omitempty"`

	// Dates and timestamps
	DatedOn        string `json:"dated_on"`
	DueOn          string `json:"due_on"`
	PaidOn         string `json:"paid_on,omitempty"`
	WrittenOffDate string `json:"written_off_date,omitempty"`
	CreatedAt      string `json:"created_at,omitempty"`
	UpdatedAt      string `json:"updated_at,omitempty"`

	// Currency and amounts
	Currency        string      `json:"currency"`
	ExchangeRate    json.Number `json:"exchange_rate,omitempty"`
	NetValue        string      `json:"net_value,omitempty"`
	TotalValue      string      `json:"total_value"`
	PaidValue       string      `json:"paid_value"`
	DueValue        string      `json:"due_value"`
	DiscountPercent json.Number `json:"discount_percent,omitempty"`

	// Sales tax
	ECStatus            string `json:"ec_status,omitempty"`
	PlaceOfSupply       string `json:"place_of_supply,omitempty"`
	InvolvesSalesTax    bool   `json:"involves_sales_tax"`
	SalesTaxValue       string `json:"sales_tax_value,omitempty"`
	SecondSalesTaxValue string `json:"second_sales_tax_value,omitempty"`
	IsInterimUKVAT      bool   `json:"is_interim_uk_vat"`

	// Construction Industry Scheme
	CISRate              string      `json:"cis_rate,omitempty"`
	CISDeductionRate     json.Number `json:"cis_deduction_rate,omitempty"`
	CISDeduction         string      `json:"cis_deduction,omitempty"`
	CISDeductionSuffered string      `json:"cis_deduction_suffered,omitempty"`

	// Payment terms and methods
	PaymentTermsInDays int                    `json:"payment_terms_in_days"`
	PaymentTerms       string                 `json:"payment_terms,omitempty"`
	PaymentURL         string                 `json:"payment_url,omitempty"`
	PaymentMethods     *InvoicePaymentMethods `json:"payment_methods,omitempty"`

	// Contact and references
	ContactName       string `json:"contact_name,omitempty"`
	ClientContactName string `json:"client_contact_name,omitempty"`
	POReference       string `json:"po_reference,omitempty"`
	Comments          string `json:"comments,omitempty"`

	// Email preferences
	SendNewInvoiceEmails bool `json:"send_new_invoice_emails"`
	SendReminderEmails   bool `json:"send_reminder_emails"`
	SendThankYouEmails   bool `json:"send_thank_you_emails"`

	// Display preferences
	OmitHeader           bool `json:"omit_header"`
	ShowProjectName      bool `json:"show_project_name"`
	AlwaysShowBICAndIBAN bool `json:"always_show_bic_and_iban"`

	// Line items
	InvoiceItems []InvoiceItem `json:"invoice_items"`
}

// InvoiceItem is a line on a FreeAgent invoice.
// Quantity and Price are decimal strings.
type InvoiceItem struct {
	URL         string      `json:"url,omitempty"`
	Position    json.Number `json:"position,omitempty"`
	Description string      `json:"description"`
	ItemType    string      `json:"item_type,omitempty"`
	Quantity    string      `json:"quantity,omitempty"`
	Price       string      `json:"price,omitempty"`

	// Sales tax
	SalesTaxRate         json.Number `json:"sales_tax_rate,omitempty"`
	SecondSalesTaxRate   json.Number `json:"second_sales_tax_rate,omitempty"`
	SalesTaxStatus       string      `json:"sales_tax_status,omitempty"`
	SecondSalesTaxStatus string      `json:"second_sales_tax_status,omitempty"`

	// Associated resources
	StockItemURL string `json:"stock_item,omitempty"`
	CategoryURL  string `json:"category,omitempty"`
	ProjectURL   string `json:"project,omitempty"`
}

// ListOptions filters the invoice list.
type ListOptions struct {
	// View selects which invoices to return. Empty uses FreeAgent's default, "all".
	View string
}

// CreateOptions describes the fields sent to FreeAgent to create a draft
// invoice. Contact and Project take resource URLs. Supply Contact, DatedOn
// (YYYY-MM-DD), and PaymentTermsInDays; zero days means due on receipt.
// Use InvoiceItems for custom lines or IncludeTimeslips for project billing.
// The SDK does not supply a default date or override payment terms.
type CreateOptions struct {
	Contact     string `json:"contact"`
	Project     string `json:"project,omitempty"`
	PropertyURL string `json:"property,omitempty"`
	DatedOn     string `json:"dated_on"`
	DueOn       string `json:"due_on,omitempty"`
	Currency    string `json:"currency,omitempty"`

	// References and contact details
	ClientContactName string `json:"client_contact_name,omitempty"`
	POReference       string `json:"po_reference,omitempty"`
	Reference         string `json:"reference,omitempty"`
	Comments          string `json:"comments,omitempty"`

	// Custom lines and project billing
	InvoiceItems     []InvoiceItem `json:"invoice_items,omitempty"`
	IncludeTimeslips string        `json:"include_timeslips,omitempty"`
	IncludeExpenses  any           `json:"include_expenses"`
	IncludeEstimates any           `json:"include_estimates"`

	// Payment terms and methods
	PaymentTermsInDays int                    `json:"payment_terms_in_days"`
	PaymentTerms       string                 `json:"payment_terms,omitempty"`
	BankAccountURL     string                 `json:"bank_account,omitempty"`
	PaymentMethods     *InvoicePaymentMethods `json:"payment_methods,omitempty"`

	// Discounts and tax
	DiscountPercent json.Number `json:"discount_percent,omitempty"`
	ExchangeRate    json.Number `json:"exchange_rate,omitempty"`
	CISRate         string      `json:"cis_rate,omitempty"`
	ECStatus        string      `json:"ec_status,omitempty"`
	PlaceOfSupply   string      `json:"place_of_supply,omitempty"`

	// Email preferences
	SendNewInvoiceEmails bool  `json:"send_new_invoice_emails"`
	SendReminderEmails   *bool `json:"send_reminder_emails,omitempty"`
	SendThankYouEmails   *bool `json:"send_thank_you_emails,omitempty"`

	// Display preferences
	OmitHeader           *bool `json:"omit_header,omitempty"`
	ShowProjectName      *bool `json:"show_project_name,omitempty"`
	AlwaysShowBICAndIBAN *bool `json:"always_show_bic_and_iban,omitempty"`
}

// InvoicePaymentMethods specifies the online payment methods available
// for an invoice. A nil field leaves the setting unspecified.
type InvoicePaymentMethods struct {
	PayPal                   *bool `json:"paypal,omitempty"`
	GoCardlessPreauth        *bool `json:"gocardless_preauth,omitempty"`
	GoCardlessInstantBankPay *bool `json:"gocardless_instant_bank_pay,omitempty"`
	Stripe                   *bool `json:"stripe,omitempty"`
	Tyl                      *bool `json:"tyl,omitempty"`
}

// RecurringInvoice embeds the invoice details of a recurring template.
// URL identifies the template. RecurringEndDate and NextRecursOn use YYYY-MM-DD.
// An empty RecurringEndDate means the schedule continues indefinitely.
type RecurringInvoice struct {
	Invoice
	Frequency        string `json:"frequency"`
	RecurringStatus  string `json:"recurring_status"`
	RecurringEndDate string `json:"recurring_end_date,omitempty"`
	NextRecursOn     string `json:"next_recurs_on"`
}

// ListRecurringOptions filters recurring invoices by status and contact.
type ListRecurringOptions struct {
	// View selects "draft", "active" or "inactive".
	// Empty uses FreeAgent's default.
	View string

	// ContactID is the internal numeric contact ID, not a resource URL.
	ContactID string
}

// TimelineItem describes an event on the invoice timeline.
// DatedOn uses YYYY-MM-DD and Amount is a decimal string.
type TimelineItem struct {
	Reference   string `json:"reference"`
	Summary     string `json:"summary"`
	Description string `json:"description"`
	DatedOn     string `json:"dated_on"`
	Amount      string `json:"amount"`
}

package bills

import "encoding/json"

// Bill describes a supplier bill or refund. Dates use YYYY-MM-DD and monetary
// amounts are decimal strings. List responses may omit BillItems.
type Bill struct {
	URL              string `json:"url"`
	ContactURL       string `json:"contact"`
	Reference        string `json:"reference"`
	PaymentReference string `json:"payment_reference,omitempty"`
	Status           string `json:"status"`
	LongStatus       string `json:"long_status"`
	Comments         string `json:"comments,omitempty"`

	DatedOn          string `json:"dated_on"`
	DueOn            string `json:"due_on"`
	PaidOn           string `json:"paid_on,omitempty"`
	Recurring        string `json:"recurring,omitempty"`
	RecurringEndDate string `json:"recurring_end_date,omitempty"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`

	Currency             string      `json:"currency"`
	ExchangeRate         json.Number `json:"exchange_rate,omitempty"`
	TotalValue           string      `json:"total_value"`
	NetValue             string      `json:"net_value"`
	PaidValue            string      `json:"paid_value"`
	DueValue             string      `json:"due_value"`
	NativeDueValue       string      `json:"native_due_value"`
	IsPaidByHirePurchase bool        `json:"is_paid_by_hire_purchase"`

	InputTotalValuesIncTax bool        `json:"input_total_values_inc_tax"`
	SalesTaxValue          string      `json:"sales_tax_value"`
	SecondSalesTaxValue    string      `json:"second_sales_tax_value,omitempty"`
	ECStatus               string      `json:"ec_status,omitempty"`
	CISDeductionBand       string      `json:"cis_deduction_band,omitempty"`
	CISDeductionRate       json.Number `json:"cis_deduction_rate,omitempty"`
	CISDeduction           string      `json:"cis_deduction,omitempty"`
	CISDeductionSuffered   string      `json:"cis_deduction_suffered,omitempty"`

	ProjectURL               string      `json:"project,omitempty"`
	PropertyURL              string      `json:"property,omitempty"`
	RebillType               string      `json:"rebill_type,omitempty"`
	RebillFactor             json.Number `json:"rebill_factor,omitempty"`
	RebillToProjectURL       string      `json:"rebill_to_project,omitempty"`
	RebilledOnInvoiceItemURL string      `json:"rebilled_on_invoice_item,omitempty"`

	Attachment *Attachment `json:"attachment,omitempty"`
	BillItems  []BillItem  `json:"bill_items,omitempty"`
}

// BillItem describes a single line of a bill, including its category and taxes.
type BillItem struct {
	URL             string `json:"url"`
	BillURL         string `json:"bill"`
	CategoryURL     string `json:"category"`
	ProjectURL      string `json:"project,omitempty"`
	Description     string `json:"description,omitempty"`
	Unit            string `json:"unit,omitempty"`
	Quantity        string `json:"quantity,omitempty"`
	TotalValue      string `json:"total_value"`
	TotalValueExTax string `json:"total_value_ex_tax"`

	ManualSalesTaxAmount string      `json:"manual_sales_tax_amount,omitempty"`
	SalesTaxRate         json.Number `json:"sales_tax_rate,omitempty"`
	SalesTaxValue        string      `json:"sales_tax_value,omitempty"`
	SalesTaxStatus       string      `json:"sales_tax_status,omitempty"`
	SecondSalesTaxRate   json.Number `json:"second_sales_tax_rate,omitempty"`
	SecondSalesTaxValue  string      `json:"second_sales_tax_value,omitempty"`
	SecondSalesTaxStatus string      `json:"second_sales_tax_status,omitempty"`
	CISDeductionRate     json.Number `json:"cis_deduction_rate,omitempty"`

	StockItemURL          string `json:"stock_item,omitempty"`
	StockItemDescription  string `json:"stock_item_description,omitempty"`
	StockAlteringQuantity string `json:"stock_altering_quantity,omitempty"`
	CapitalAssetURL       string `json:"capital_asset,omitempty"`
	// Deprecated: Use CapitalAssetURL to fetch the asset's depreciation profile.
	DepreciationSchedule string `json:"depreciation_schedule,omitempty"`
}

// Attachment describes a bill's attached file and its temporary download URL.
// FileSize is measured in bytes.
type Attachment struct {
	URL         string `json:"url"`
	ContentSrc  string `json:"content_src"`
	ContentType string `json:"content_type"`
	FileName    string `json:"file_name"`
	FileSize    int    `json:"file_size"`
	Description string `json:"description,omitempty"`
}

// ListOptions specifies optional filters when listing bills.
// Leave fields empty to omit them from the request.
type ListOptions struct {
	// View selects open, overdue, open_or_overdue, open_or_overdue_payments,
	// open_or_overdue_refunds, paid, recurring, hire_purchase or cis.
	// An empty string or "all" uses FreeAgent's default view.
	View         string
	FromDate     string // YYYY-MM-DD
	ToDate       string // YYYY-MM-DD
	UpdatedSince string // ISO 8601 timestamp

	// NestedBillItems includes each bill's line items in the list response.
	NestedBillItems bool

	ContactID string // Internal numeric contact ID, not a URL
	ProjectID string // Internal numeric project ID, not a URL
}

// CreateOptions describes a supplier bill. Contact and Project are resource URLs.
// DatedOn, DueOn and RecurringEndDate use YYYY-MM-DD. A nil InputTotalValuesIncTax
// leaves the currency-dependent default to FreeAgent.
type CreateOptions struct {
	Contact                string            `json:"contact"`
	Reference              string            `json:"reference"`
	PaymentReference       string            `json:"payment_reference,omitempty"`
	DatedOn                string            `json:"dated_on"`
	DueOn                  string            `json:"due_on"`
	Currency               string            `json:"currency,omitempty"`
	ExchangeRate           json.Number       `json:"exchange_rate,omitempty"`
	InputTotalValuesIncTax *bool             `json:"input_total_values_inc_tax,omitempty"`
	IsPaidByHirePurchase   bool              `json:"is_paid_by_hire_purchase,omitempty"`
	ECStatus               string            `json:"ec_status,omitempty"`
	Comments               string            `json:"comments,omitempty"`
	Project                string            `json:"project,omitempty"`
	PropertyURL            string            `json:"property,omitempty"`
	RebillType             string            `json:"rebill_type,omitempty"`
	RebillFactor           json.Number       `json:"rebill_factor,omitempty"`
	Recurring              string            `json:"recurring,omitempty"`
	RecurringEndDate       string            `json:"recurring_end_date,omitempty"`
	Attachment             *BillAttachment   `json:"attachment,omitempty"`
	BillItems              []BillItemOptions `json:"bill_items"`
}

// BillItemOptions describes a bill line. Supply a category URL and a decimal
// amount in TotalValue (including tax) or TotalValueExTax (excluding tax).
type BillItemOptions struct {
	Category              string      `json:"category"`
	Description           string      `json:"description,omitempty"`
	TotalValue            string      `json:"total_value,omitempty"`
	TotalValueExTax       string      `json:"total_value_ex_tax,omitempty"`
	ManualSalesTaxAmount  string      `json:"manual_sales_tax_amount,omitempty"`
	SalesTaxRate          json.Number `json:"sales_tax_rate,omitempty"`
	SecondSalesTaxRate    json.Number `json:"second_sales_tax_rate,omitempty"`
	SalesTaxStatus        string      `json:"sales_tax_status,omitempty"`
	SecondSalesTaxStatus  string      `json:"second_sales_tax_status,omitempty"`
	Unit                  string      `json:"unit,omitempty"`
	Quantity              string      `json:"quantity,omitempty"`
	StockItemURL          string      `json:"stock_item,omitempty"`
	StockAlteringQuantity string      `json:"stock_altering_quantity,omitempty"`
	ProjectURL            string      `json:"project,omitempty"`
}

// BillAttachment uploads a file with a bill. Data is up to 5 MB of raw bytes,
// encoded as base64 by encoding/json. Use application/x-pdf for PDF files.
type BillAttachment struct {
	Data        []byte `json:"data"`
	FileName    string `json:"file_name"`
	Description string `json:"description,omitempty"`
	ContentType string `json:"content_type"`
}

// UpdateOptions changes only the supplied bill fields. Nil pointers leave fields
// unchanged. Use a pointer to an empty string to clear an optional text field.
// BillItems contains individual changes, not a replacement list.
type UpdateOptions struct {
	Contact                *string                 `json:"contact,omitempty"`
	Reference              *string                 `json:"reference,omitempty"`
	PaymentReference       *string                 `json:"payment_reference,omitempty"`
	DatedOn                *string                 `json:"dated_on,omitempty"`
	DueOn                  *string                 `json:"due_on,omitempty"`
	Currency               *string                 `json:"currency,omitempty"`
	ExchangeRate           *json.Number            `json:"exchange_rate,omitempty"`
	InputTotalValuesIncTax *bool                   `json:"input_total_values_inc_tax,omitempty"`
	IsPaidByHirePurchase   *bool                   `json:"is_paid_by_hire_purchase,omitempty"`
	ECStatus               *string                 `json:"ec_status,omitempty"`
	Comments               *string                 `json:"comments,omitempty"`
	Project                *string                 `json:"project,omitempty"`
	PropertyURL            *string                 `json:"property,omitempty"`
	RebillType             *string                 `json:"rebill_type,omitempty"`
	RebillFactor           *json.Number            `json:"rebill_factor,omitempty"`
	Recurring              *string                 `json:"recurring,omitempty"`
	RecurringEndDate       *string                 `json:"recurring_end_date,omitempty"`
	Attachment             *BillAttachment         `json:"attachment,omitempty"`
	BillItems              []UpdateBillItemOptions `json:"bill_items,omitempty"`
}

// UpdateBillItemOptions describes one line change. Leave URL empty to add a
// line, supply its resource URL to edit it, or supply only URL and Destroy: 1
// to remove it. Nil fields on an existing line are left unchanged.
type UpdateBillItemOptions struct {
	URL                   string       `json:"url"`
	Destroy               int          `json:"_destroy,omitempty"`
	Category              *string      `json:"category,omitempty"`
	Description           *string      `json:"description,omitempty"`
	TotalValue            *string      `json:"total_value,omitempty"`
	TotalValueExTax       *string      `json:"total_value_ex_tax,omitempty"`
	ManualSalesTaxAmount  *string      `json:"manual_sales_tax_amount,omitempty"`
	SalesTaxRate          *json.Number `json:"sales_tax_rate,omitempty"`
	SecondSalesTaxRate    *json.Number `json:"second_sales_tax_rate,omitempty"`
	SalesTaxStatus        *string      `json:"sales_tax_status,omitempty"`
	SecondSalesTaxStatus  *string      `json:"second_sales_tax_status,omitempty"`
	Unit                  *string      `json:"unit,omitempty"`
	Quantity              *string      `json:"quantity,omitempty"`
	StockItemURL          *string      `json:"stock_item,omitempty"`
	StockAlteringQuantity *string      `json:"stock_altering_quantity,omitempty"`
	ProjectURL            *string      `json:"project,omitempty"`
}

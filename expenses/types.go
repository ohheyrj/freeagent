package expenses

import "encoding/json"

// ExpenseAttachment describes a new file attached to an expense.
// Data holds raw file bytes, which are base64-encoded during JSON
// marshalling. Provide a filename and up to 5,000,000 bytes of nonempty data.
// ContentType must be image/png, image/x-png, image/jpeg, image/jpg,
// image/gif, or application/x-pdf.
type ExpenseAttachment struct {
	Data        []byte `json:"data"`
	FileName    string `json:"file_name"`
	Description string `json:"description,omitempty"`
	ContentType string `json:"content_type"`
}

// ExpenseFields contains the attributes shared by expense requests and responses.
type ExpenseFields struct {
	UserURL          string `json:"user"`
	Category         string `json:"category"`
	DatedOn          string `json:"dated_on"`
	Description      string `json:"description"`
	ReceiptReference string `json:"receipt_reference,omitempty"`

	// Currency and amounts
	Currency         string      `json:"currency,omitempty"`
	GrossValue       json.Number `json:"gross_value,omitempty"`
	NativeGrossValue json.Number `json:"native_gross_value,omitempty"`

	// Sales tax
	SalesTaxRate         json.Number `json:"sales_tax_rate,omitempty"`
	SalesTaxValue        json.Number `json:"sales_tax_value,omitempty"`
	NativeSalesTaxValue  json.Number `json:"native_sales_tax_value,omitempty"`
	ManualSalesTaxAmount json.Number `json:"manual_sales_tax_amount,omitempty"`
	SalesTaxStatus       string      `json:"sales_tax_status,omitempty"`
	SecondSalesTaxRate   json.Number `json:"second_sales_tax_rate,omitempty"`
	SecondSalesTaxStatus string      `json:"second_sales_tax_status,omitempty"`
	ECStatus             string      `json:"ec_status,omitempty"`

	// Stock
	StockItemURL          string      `json:"stock_item,omitempty"`
	StockItemDescription  string      `json:"stock_item_description,omitempty"`
	StockAlteringQuantity json.Number `json:"stock_altering_quantity,omitempty"`

	// Projects and rebilling
	ProjectURL         string      `json:"project,omitempty"`
	RebillType         string      `json:"rebill_type,omitempty"`
	RebillFactor       json.Number `json:"rebill_factor,omitempty"`
	RebillToProjectURL string      `json:"rebill_to_project,omitempty"`

	// Recurring expenses
	Recurring        string `json:"recurring,omitempty"`
	NextRecursOn     string `json:"next_recurs_on,omitempty"`
	RecurringEndDate string `json:"recurring_end_date,omitempty"`

	// Mileage and vehicle details
	Mileage            json.Number `json:"mileage,omitempty"`
	VehicleType        string      `json:"vehicle_type,omitempty"`
	EngineType         string      `json:"engine_type,omitempty"`
	EngineSize         string      `json:"engine_size,omitempty"`
	ReclaimMileage     json.Number `json:"reclaim_mileage,omitempty"`
	InitialRateMileage json.Number `json:"initial_rate_mileage,omitempty"`
	ReclaimMileageRate json.Number `json:"reclaim_mileage_rate,omitempty"`
	RebillMileageRate  json.Number `json:"rebill_mileage_rate,omitempty"`
	HaveVATReceipt     bool        `json:"have_vat_receipt"`

	// Property
	PropertyURL string `json:"property,omitempty"`
}

// Attachment describes a file and its temporary download URLs. FileSize is
// measured in bytes. ExpiresAt indicates when the ContentSrc URLs expire.
type Attachment struct {
	URL              string `json:"url"`
	ContentSrc       string `json:"content_src"`
	ContentSrcMedium string `json:"content_src_medium"`
	ContentSrcSmall  string `json:"content_src_small"`
	ExpiresAt        string `json:"expires_at"`
	ContentType      string `json:"content_type"`
	FileName         string `json:"file_name"`
	FileSize         int    `json:"file_size"`
	Description      string `json:"description"`
}

// Expense describes an expense returned by FreeAgent.
type Expense struct {
	ExpenseFields

	ExpenseURL           string            `json:"url"`
	CreatedAt            string            `json:"created_at"`
	UpdatedAt            string            `json:"updated_at"`
	RebilledOnInvoiceURL string            `json:"rebilled_on_invoice,omitempty"`
	TrackingGroups       []json.RawMessage `json:"tracking_groups,omitempty"`
	Attachment           *Attachment       `json:"attachment,omitempty"`

	// Capital assets
	CapitalAssetURL string `json:"capital_asset,omitempty"`
	// Deprecated: Fetch the capital asset using CapitalAssetURL
	// to retrieve its depreciation profile.
	DepreciationSchedule string `json:"depreciation_schedule,omitempty"`
}

// CreateOptions describes a new expense. Set Attachment to upload a
// new file or FileURL to link an existing one, but not both.
type CreateOptions struct {
	ExpenseFields

	Attachment          *ExpenseAttachment `json:"attachment,omitempty"`
	FileURL             string             `json:"file,omitempty"`
	TrackingGroupLabels []string           `json:"tracking_group_labels,omitempty"`
}

// ListOptions specifies optional filters when listing expenses.
// Leave fields empty to omit them from the request.
type ListOptions struct {
	// View filter
	View string

	// Date filters
	FromDate     string // YYYY-MM-DD
	ToDate       string // YYYY-MM-DD
	UpdatedSince string // ISO 8601 timestamp

	// Project filter
	ProjectID string // Internal numeric project ID
}

// MileageSettings contains historical engine options and mileage rates.
type MileageSettings struct {
	EngineTypeAndSizeOptions []EngineTypeAndSizeOptions `json:"engine_type_and_size_options"`
	MileageRates             []MileageRatePeriod        `json:"mileage_rates"`
}

// EngineTypeAndSizeOptions describes the available engine types and sizes
// for a given date range. Dates use YYYY-MM-DD.
type EngineTypeAndSizeOptions struct {
	From  string              `json:"from"`
	To    string              `json:"to"`
	Value map[string][]string `json:"value"`
}

// MileageRatePeriod describes the mileage rates applicable to a date range.
// Dates use YYYY-MM-DD.
type MileageRatePeriod struct {
	From  string       `json:"from"`
	To    string       `json:"to"`
	Value MileageRates `json:"value"`
}

// MileageRates contains vehicle-specific rates and the mileage threshold
// above which the additional rate applies.
type MileageRates struct {
	Car            MileageRate `json:"Car"`
	Motorcycle     MileageRate `json:"Motorcycle"`
	Bicycle        MileageRate `json:"Bicycle"`
	BasicRateLimit int         `json:"basic_rate_limit"`
}

// MileageRate contains the basic and additional rates for a vehicle.
// Both rates are decimal strings.
type MileageRate struct {
	BasicRate      string `json:"basic_rate"`
	AdditionalRate string `json:"additional_rate"`
}

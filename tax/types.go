package tax

// CorpTaxReturn describes a Corporation Tax period, its filing status, and its
// payment details. AmountDue is a decimal string.
type CorpTaxReturn struct {
	URL            string `json:"url"`
	PeriodEndsOn   string `json:"period_ends_on"`
	PeriodStartsOn string `json:"period_starts_on"`
	FilingDueOn    string `json:"filing_due_on"`
	FilingStatus   string `json:"filing_status"`
	FiledAt        string `json:"filed_at"`
	FiledReference string `json:"filed_reference"`
	AmountDue      string `json:"amount_due"`
	PaymentDueOn   string `json:"payment_due_on"`
	PaymentStatus  string `json:"payment_status"`
}

// SelfAssessmentReturn describes a user's income tax period, filing status,
// and payments.
type SelfAssessmentReturn struct {
	URL            string                  `json:"url"`
	PeriodEndsOn   string                  `json:"period_ends_on"`
	PeriodStartsOn string                  `json:"period_starts_on"`
	FilingDueOn    string                  `json:"filing_due_on"`
	FilingStatus   string                  `json:"filing_status"`
	FiledAt        string                  `json:"filed_at"`
	FiledReference string                  `json:"filed_reference"`
	Payments       []SelfAssessmentPayment `json:"payments"`
}

// SelfAssessmentPayment describes an amount due for a Self Assessment return.
// AmountDue is a signed decimal string, and Status may be empty.
type SelfAssessmentPayment struct {
	Label     string `json:"label"`
	AmountDue string `json:"amount_due"`
	DueOn     string `json:"due_on"`
	Status    string `json:"status"`
}

// VATReturnPayment describes a payment or refund due on a VAT return.
// AmountDue is a signed decimal string.
type VATReturnPayment struct {
	Label     string `json:"label"`
	AmountDue string `json:"amount_due"`
	DueOn     string `json:"due_on"`
	Status    string `json:"status"`
}

// VATReturnBreakdownRow describes one numbered box on a VAT return.
// Value is a decimal string.
type VATReturnBreakdownRow struct {
	Title     string `json:"title"`
	Value     string `json:"value"`
	Key       string `json:"key"`
	BoxNumber int    `json:"box_number"`
}

// VATReturnBreakdown contains the title and box values of a VAT return.
type VATReturnBreakdown struct {
	Title string                  `json:"title"`
	Rows  []VATReturnBreakdownRow `json:"rows"`
}

// VATReturn describes a VAT period, its filing status, and any payments or refunds.
type VATReturn struct {
	URL            string              `json:"url"`
	PeriodEndsOn   string              `json:"period_ends_on"`
	PeriodStartsOn string              `json:"period_starts_on"`
	FilingDueOn    string              `json:"filing_due_on"`
	FilingStatus   string              `json:"filing_status"`
	FiledAt        string              `json:"filed_at"`
	FiledReference string              `json:"filed_reference"`
	Payments       []VATReturnPayment  `json:"payments"`
	Breakdown      *VATReturnBreakdown `json:"breakdown,omitempty"`
}

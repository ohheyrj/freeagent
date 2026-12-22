package payroll

// TaxYear contains the payroll periods and payments for a UK tax year.
// FreeAgent identifies the year by its end year, e.g. 2026 for 2025/26.
type TaxYear struct {
	Periods  []Period  `json:"periods"`
	Payments []Payment `json:"payments"`
}

// Period describes a payroll run. Number is zero-based (0–11). DatedOn is
// the pay date in YYYY-MM-DD format. Only the period detail includes payslips.
type Period struct {
	URL       string `json:"url"`
	Number    int    `json:"period"`
	Frequency string `json:"frequency"`
	DatedOn   string `json:"dated_on"`
	// Status is unfiled, pending, rejected, partially_filed or filed.
	Status                              string    `json:"status"`
	EmploymentAllowanceClaimed          bool      `json:"employment_allowance_claimed"`
	EmploymentAllowanceAmount           string    `json:"employment_allowance_amount"`
	ConstructionIndustrySchemeDeduction string    `json:"construction_industry_scheme_deduction"`
	CreatedAt                           string    `json:"created_at"`
	UpdatedAt                           string    `json:"updated_at"`
	Payslips                            []Payslip `json:"payslips,omitempty"`
}

// Payment describes a payroll liability. DueOn uses YYYY-MM-DD and AmountDue
// is a decimal string. Status may be omitted when no payment is due.
type Payment struct {
	DueOn     string `json:"due_on"`
	AmountDue string `json:"amount_due"`
	Status    string `json:"status,omitempty"`
}

// Payslip describes one employee's pay and deductions for a payroll period.
// Amounts, percentages and hours are decimal strings. DatedOn uses YYYY-MM-DD.
type Payslip struct {
	UserURL          string `json:"user"`
	TaxCode          string `json:"tax_code"`
	DatedOn          string `json:"dated_on"`
	Frequency        string `json:"frequency"`
	Week1Month1Basis bool   `json:"week_1_month_1_basis"`
	HoursWorked      string `json:"hours_worked,omitempty"`
	LeavingPayslip   bool   `json:"leaving_payslip"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`

	// Earnings
	BasicPay         string `json:"basic_pay"`
	Overtime         string `json:"overtime"`
	Commission       string `json:"commission"`
	Bonus            string `json:"bonus"`
	Allowance        string `json:"allowance"`
	AbsencePayments  string `json:"absence_payments"`
	OtherPayments    string `json:"other_payments"`
	DeductionFreePay string `json:"deduction_free_pay"`

	// Statutory pay
	StatutorySickPay                string `json:"statutory_sick_pay"`
	StatutoryMaternityPay           string `json:"statutory_maternity_pay"`
	StatutoryPaternityPay           string `json:"statutory_paternity_pay"`
	AdditionalStatutoryPaternityPay string `json:"additional_statutory_paternity_pay"`
	StatutoryAdoptionPay            string `json:"statutory_adoption_pay"`
	StatutoryParentalBereavementPay string `json:"statutory_parental_bereavement_pay"`
	StatutoryNeonatalCarePay        string `json:"statutory_neonatal_care_pay"`

	// Income tax and National Insurance
	TaxDeducted                      string `json:"tax_deducted"`
	EmployeeNI                       string `json:"employee_ni"`
	EmployerNI                       string `json:"employer_ni"`
	NICalcType                       string `json:"ni_calc_type"`
	NILetter                         string `json:"ni_letter"`
	DeductionsSubjectToNICButNotPAYE string `json:"deductions_subject_to_nic_but_not_paye"`

	// Student and postgraduate loans
	DeductStudentLoan         bool   `json:"deduct_student_loan"`
	StudentLoanDeductionsPlan string `json:"student_loan_deductions_plan,omitempty"`
	StudentLoanDeduction      string `json:"student_loan_deduction"`
	DeductPostgradLoan        bool   `json:"deduct_postgrad_loan"`
	PostgradLoanDeduction     string `json:"postgrad_loan_deduction"`

	// Pension percentages and pensionable earnings are only provided for
	// automatic pension contribution calculations.
	EmployeePension                string `json:"employee_pension"`
	EmployerPension                string `json:"employer_pension"`
	EmployeePensionPercentage      string `json:"employee_pension_percentage,omitempty"`
	EmployerPensionPercentage      string `json:"employer_pension_percentage,omitempty"`
	PensionEarningsAmount          string `json:"pension_earnings_amount,omitempty"`
	PensionContributionSelection   string `json:"pension_contribution_selection"`
	EmployeePensionNotUnderNetPay  string `json:"employee_pension_not_under_net_pay"`
	EmployeePensionSalarySacrifice string `json:"employee_pension_salary_sacrifice"`

	// Other deductions
	Attachments                    string `json:"attachments"` // Attachment deductions, not files.
	PayrollGiving                  string `json:"payroll_giving"`
	OtherDeductions                string `json:"other_deductions"`
	OtherDeductionsFromNetPay      string `json:"other_deductions_from_net_pay"`
	OtherSalarySacrificeDeductions string `json:"other_salary_sacrifice_deductions"`
}

// PaymentStatus selects an action for [SetPaymentStatus]. Its values are not
// the status strings returned in [Payment.Status].
type PaymentStatus string

const (
	// MarkAsPaid records a payment as paid.
	MarkAsPaid PaymentStatus = "mark_as_paid"
	// MarkAsUnpaid records a payment as unpaid.
	MarkAsUnpaid PaymentStatus = "mark_as_unpaid"
)

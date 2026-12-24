package users

import (
	"encoding/json"

	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// User represents a FreeAgent user, their permissions and optional payroll profile.
type User struct {
	URL                   string          `json:"url"`
	FirstName             string          `json:"first_name"`
	LastName              string          `json:"last_name"`
	Email                 string          `json:"email"`
	NINumber              string          `json:"ni_number"`
	UniqueTaxReference    string          `json:"unique_tax_reference"`
	Role                  string          `json:"role"`
	OpeningMileage        json.Number     `json:"opening_mileage"`
	SendInvitation        bool            `json:"send_invitation"`
	PermissionLevel       int             `json:"permission_level"`
	CreatedAt             string          `json:"created_at"`
	UpdatedAt             string          `json:"updated_at"`
	CurrentPayrollProfile *PayrollProfile `json:"current_payroll_profile,omitempty"`
}

// PayrollProfile contains the user's previous employment totals
// for the current tax year.
type PayrollProfile struct {
	TotalPayInPreviousEmployment json.Number `json:"total_pay_in_previous_employment"`
	TotalTaxInPreviousEmployment json.Number `json:"total_tax_in_previous_employment"`
}

// ID extracts the internal numeric ID from the user's URL without an HTTP request.
func (u User) ID() (string, error) {
	return validate.IDFromURL("user", u.URL)
}

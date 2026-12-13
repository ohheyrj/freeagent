package freeagent

import (
	"fmt"
	"net/http"
	"time"
)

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

// ListCurrentUserSelfAssessmentReturns lists Self Assessment returns for the
// authenticated user, resolving the user's ID before fetching the returns.
func (c *Client) ListCurrentUserSelfAssessmentReturns() ([]SelfAssessmentReturn, error) {
	userID, err := c.currentUserID()
	if err != nil {
		return nil, fmt.Errorf("fetch current user id: %w", err)
	}
	endpoint := "/users/" + userID + "/self_assessment_returns"
	return Paginate[SelfAssessmentReturn](c, endpoint, "self_assessment_returns")
}

// GetCurrentUserSelfAssessmentReturn fetches one Self Assessment return for the
// authenticated user. Pass the period-end date in YYYY-MM-DD format.
func (c *Client) GetCurrentUserSelfAssessmentReturn(periodEndsOn string) (SelfAssessmentReturn, error) {
	if _, err := time.Parse(time.DateOnly, periodEndsOn); err != nil {
		return SelfAssessmentReturn{}, fmt.Errorf("invalid period-end date %q: %w", periodEndsOn, err)
	}
	userID, err := c.currentUserID()
	if err != nil {
		return SelfAssessmentReturn{}, fmt.Errorf("fetch current user id: %w", err)
	}
	endpoint := "/users/" + userID + "/self_assessment_returns/" + periodEndsOn
	var result struct {
		SelfAssessmentReturn SelfAssessmentReturn `json:"self_assessment_return"`
	}
	if err := c.APIRequest(http.MethodGet, endpoint, nil, &result); err != nil {
		return SelfAssessmentReturn{}, fmt.Errorf("fetch self assessment tax return: %w", err)
	}
	return result.SelfAssessmentReturn, nil
}

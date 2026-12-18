package tax

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/ohheyrj/freeagent"
)

// ListSelfAssessmentReturns lists Self Assessment returns for the specified
// user with automatic pagination. Pass a positive numeric user ID.
func ListSelfAssessmentReturns(c *freeagent.Client, userID string) ([]SelfAssessmentReturn, error) {
	// To be moved to validations package when created.
	if n, err := strconv.ParseUint(userID, 10, 64); err != nil || n == 0 {
		return nil, fmt.Errorf("invalid user ID %q: must be a positive integer", userID)
	}

	endpoint := "/users/" + userID + "/self_assessment_returns"
	return freeagent.Paginate[SelfAssessmentReturn](c, endpoint, "self_assessment_returns")
}

// GetSelfAssessmentReturn fetches one Self Assessment return for the specified
// user. Pass a positive numeric user ID and period-end date in YYYY-MM-DD format.
func GetSelfAssessmentReturn(c *freeagent.Client, userID, periodEndsOn string) (SelfAssessmentReturn, error) {
	if _, err := time.Parse(time.DateOnly, periodEndsOn); err != nil {
		return SelfAssessmentReturn{}, fmt.Errorf("invalid period-end date %q: %w", periodEndsOn, err)
	}
	// To be moved to validations package when created.
	if n, err := strconv.ParseUint(userID, 10, 64); err != nil || n == 0 {
		return SelfAssessmentReturn{}, fmt.Errorf("invalid user ID %q: must be a positive integer", userID)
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

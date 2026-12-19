package tax

import (
	"fmt"
	"net/http"
	"time"

	"github.com/ohheyrj/freeagent"
	"github.com/ohheyrj/freeagent/internal/validate"
)

// ListSelfAssessmentReturns lists Self Assessment returns for the specified
// user with automatic pagination. Pass a positive numeric user ID.
func ListSelfAssessmentReturns(c *freeagent.Client, userID string) ([]SelfAssessmentReturn, error) {
	if err := validate.ID("user", userID); err != nil {
		return nil, err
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
	if err := validate.ID("user", userID); err != nil {
		return SelfAssessmentReturn{}, err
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

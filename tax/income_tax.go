package tax

import (
	"context"
	"fmt"
	"time"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// ListSelfAssessmentReturns lists Self Assessment returns for the specified
// user with automatic pagination. Pass a positive numeric user ID.
func ListSelfAssessmentReturns(ctx context.Context, c *freeagent.Client, userID string) ([]SelfAssessmentReturn, error) {
	if err := validate.ID("user", userID); err != nil {
		return nil, err
	}

	path := endpoint.Users + "/" + userID + "/self_assessment_returns"
	return freeagent.Paginate[SelfAssessmentReturn](ctx, c, path, "self_assessment_returns")
}

// GetSelfAssessmentReturn fetches one Self Assessment return for the specified
// user. Pass a positive numeric user ID and period-end date in YYYY-MM-DD format.
func GetSelfAssessmentReturn(ctx context.Context, c *freeagent.Client, userID, periodEndsOn string) (SelfAssessmentReturn, error) {
	if _, err := time.Parse(time.DateOnly, periodEndsOn); err != nil {
		return SelfAssessmentReturn{}, fmt.Errorf("invalid period-end date %q: %w", periodEndsOn, err)
	}
	if err := validate.ID("user", userID); err != nil {
		return SelfAssessmentReturn{}, err
	}

	path := endpoint.Users + "/" + userID + "/self_assessment_returns/" + periodEndsOn
	result, err := response.Get[SelfAssessmentReturn](ctx, c, path, "self_assessment_return")
	if err != nil {
		return SelfAssessmentReturn{}, fmt.Errorf("fetch self assessment tax return: %w", err)
	}
	return result, nil
}

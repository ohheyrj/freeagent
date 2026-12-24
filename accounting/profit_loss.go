package accounting

import (
	"context"
	"fmt"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
)

// GetProfitAndLossSummary fetches the summary for FreeAgent's default period,
// the current accounting year to date.
func GetProfitAndLossSummary(ctx context.Context, c *freeagent.Client) (ProfitAndLossSummary, error) {
	result, err := response.Get[ProfitAndLossSummary](ctx, c, endpoint.ProfitAndLossSummary, "profit_and_loss_summary")
	if err != nil {
		return ProfitAndLossSummary{}, fmt.Errorf("fetch profit and loss: %w", err)
	}
	return result, nil
}

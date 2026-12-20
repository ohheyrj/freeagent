package accounting

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ohheyrj/freeagent"
)

// GetProfitAndLossSummary fetches the summary for FreeAgent's default period,
// the current accounting year to date.
func GetProfitAndLossSummary(ctx context.Context, c *freeagent.Client) (ProfitAndLossSummary, error) {
	var result struct {
		ProfitAndLossSummary ProfitAndLossSummary `json:"profit_and_loss_summary"`
	}
	endpoint := "/accounting/profit_and_loss/summary"
	if err := c.APIRequest(ctx, http.MethodGet, endpoint, nil, &result); err != nil {
		return ProfitAndLossSummary{}, fmt.Errorf("fetch profit and loss: %w", err)
	}
	return result.ProfitAndLossSummary, nil
}

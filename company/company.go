package company

import (
	"context"
	"fmt"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
)

// GetInfo fetches basic information about the authenticated company.
func GetInfo(ctx context.Context, c *freeagent.Client) (Info, error) {
	result, err := response.Get[Info](ctx, c, endpoint.Company, "company")
	if err != nil {
		return Info{}, fmt.Errorf("fetch company: %w", err)
	}
	return result, nil
}

// ListBusinessCategories returns the names FreeAgent accepts for a company's
// business category. These are not accounting categories.
func ListBusinessCategories(ctx context.Context, c *freeagent.Client) ([]string, error) {
	path := endpoint.Company + "/business_categories"
	result, err := response.Get[[]string](ctx, c, path, "business_categories")
	if err != nil {
		return nil, fmt.Errorf("fetch categories: %w", err)
	}
	return result, nil
}

// GetTaxTimeline fetches upcoming deadlines and payments. It requires
// FreeAgent's Tax, Accounting and Users access level.
func GetTaxTimeline(ctx context.Context, c *freeagent.Client) ([]TaxTimelineItem, error) {
	path := endpoint.Company + "/tax_timeline"
	result, err := response.Get[[]TaxTimelineItem](ctx, c, path, "timeline_items")
	if err != nil {
		return nil, fmt.Errorf("fetch tax timeline: %w", err)
	}
	return result, nil
}

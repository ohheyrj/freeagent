package company

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ohheyrj/freeagent"
)

// GetInfo fetches basic information about the authenticated company.
func GetInfo(ctx context.Context, c *freeagent.Client) (Info, error) {
	var result struct {
		Info Info `json:"company"`
	}
	endpoint := "/company"
	if err := c.APIRequest(ctx, http.MethodGet, endpoint, nil, &result); err != nil {
		return Info{}, fmt.Errorf("fetch company: %w", err)
	}
	return result.Info, nil
}

// ListBusinessCategories returns the names FreeAgent accepts for a company's
// business category. These are not accounting categories.
func ListBusinessCategories(ctx context.Context, c *freeagent.Client) ([]string, error) {
	var result struct {
		Categories []string `json:"business_categories"`
	}
	endpoint := "/company/business_categories"
	if err := c.APIRequest(ctx, http.MethodGet, endpoint, nil, &result); err != nil {
		return nil, fmt.Errorf("fetch categories: %w", err)
	}
	return result.Categories, nil
}

// GetTaxTimeline fetches upcoming deadlines and payments. It requires
// FreeAgent's Tax, Accounting and Users access level.
func GetTaxTimeline(ctx context.Context, c *freeagent.Client) ([]TaxTimelineItem, error) {
	var result struct {
		TaxTimeline []TaxTimelineItem `json:"timeline_items"`
	}
	endpoint := "/company/tax_timeline"
	if err := c.APIRequest(ctx, http.MethodGet, endpoint, nil, &result); err != nil {
		return nil, fmt.Errorf("fetch tax timeline: %w", err)
	}
	return result.TaxTimeline, nil
}

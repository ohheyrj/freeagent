package bankaccounts

import (
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"strings"

	"github.com/ohheyrj/freeagent/freeagent"
	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
	"github.com/spf13/cobra"
)

func init() {
	Cmd.AddCommand(newExplanationsCommand(freeagent.NewClient))
}

func newExplanationsCommand(newClient func() (*freeagent.Client, error)) *cobra.Command {
	var accountID string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "explanations",
		Short: "List transaction explanations for a bank account",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(accountID) == "" {
				return fmt.Errorf("--account is required")
			}
			client, err := newClient()
			if err != nil {
				return err
			}
			explanations, err := client.ListBankTransactionExplanations(accountID)
			if err != nil {
				return err
			}
			if asJSON {
				if explanations == nil {
					explanations = []freeagent.BankTransactionExplanation{}
				}
				enc := json.NewEncoder(cmd.OutOrStdout())
				enc.SetIndent("", "  ")
				return enc.Encode(explanations)
			}
			categoryNames := make(map[string]string)
			categories, err := client.ListCategories(freeagent.ListCategoriesOptions{})
			if err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "Could not load category names; showing codes: %v\n", err)
			} else {
				for _, group := range [][]freeagent.Category{
					categories.AdminExpenses, categories.CostOfSales,
					categories.Income, categories.General,
				} {
					for _, category := range group {
						categoryNames[category.URL] = category.Description
					}
				}
			}

			rows := make([][]string, 0, len(explanations))
			for _, e := range explanations {
				attachment := "No"
				if e.HasAttachment() {
					attachment = "Yes"
				}
				review := "No"
				if e.MarkedForReview {
					review = "Yes"
				}
				category := resourceID(e.CategoryURL)
				if name := categoryNames[e.CategoryURL]; name != "" {
					category = fmt.Sprintf("%s (%s)", name, category)
				}
				rows = append(rows, []string{
					e.DatedOn, e.Description, e.GrossValue, category, review, attachment, resourceID(e.URL), resourceID(e.BankTransactionURL),
				})

			}
			table := tablewriter.NewTable(
				cmd.OutOrStdout(),
				tablewriter.WithColumnWidths(tw.Mapper[int, int]{1: 40}),
				tablewriter.WithRowAutoWrap(tw.WrapNormal),
			)
			table.Header([]string{
				"Date", "Description", "Amount", "Category code",
				"Needs review", "Attachment", "Explanation ID", "Transaction ID",
			})
			if err := table.Bulk(rows); err != nil {
				return err
			}
			return table.Render()
		},
	}
	cmd.Flags().StringVar(&accountID, "account", "", "bank account ID (required)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "output as JSON")
	return cmd
}

func resourceID(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || u.Path == "" || u.Path == "/" {
		return ""
	}
	return path.Base(u.Path)
}

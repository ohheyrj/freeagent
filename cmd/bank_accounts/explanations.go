package bankaccounts

import (
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"strings"

	"github.com/ohheyrj/freeagent/freeagent"
	"github.com/olekukonko/tablewriter"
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

			rows := make([][]string, 0, len(explanations))
			for _, e := range explanations {
				attachment := "No"
				if e.HasAttachment() {
					attachment = "Yes"
				}
				rows = append(rows, []string{
					resourceID(e.URL), resourceID(e.BankTransactionURL), resourceID(e.CategoryURL), attachment,
				})
			}
			table := tablewriter.NewWriter(cmd.OutOrStdout())
			table.Header([]string{"Explanation ID", "Transaction ID", "Category code", "Attachment"})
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

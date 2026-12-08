package invoices

import (
	"path"

	api "github.com/ohheyrj/freeagent/freeagent"
	"github.com/ohheyrj/freeagent/internal/output"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List invoices",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		view, _ := cmd.Flags().GetString("view")
		asJSON, _ := cmd.Flags().GetBool("json")
		client, err := api.NewClient()
		if err != nil {
			return err
		}
		return listInvoices(client, view, asJSON)
	},
}

func init() {
	listCmd.Flags().String("view", "", "filter by view (e.g. draft, overdue, last_3_months; default all)")
	listCmd.Flags().Bool("json", false, "output as JSON")
	Cmd.AddCommand(listCmd)
}

func listInvoices(c *api.Client, view string, asJSON bool) error {
	invoices, err := c.ListInvoices(api.ListInvoicesOptions{View: view})
	if err != nil {
		return err
	}

	type invoiceOut struct {
		ID        string `json:"id"`
		Reference string `json:"reference"`
		Status    string `json:"status"`
		DueOn     string `json:"due_on"`
		Total     string `json:"total_value"`
		Due       string `json:"due_value"`
		Currency  string `json:"currency"`
	}

	out := make([]invoiceOut, 0, len(invoices))
	for _, invoice := range invoices {
		id := ""
		if invoice.URL != "" {
			id = path.Base(invoice.URL)
		}
		out = append(out, invoiceOut{
			ID:        id,
			Reference: invoice.Reference,
			Status:    invoice.Status,
			DueOn:     invoice.DueOn,
			Total:     invoice.TotalValue,
			Due:       invoice.DueValue,
			Currency:  invoice.Currency,
		})
	}

	if asJSON {
		return output.JSON(out)
	}

	rows := make([][]string, 0, len(out))
	for _, invoice := range out {
		rows = append(rows, []string{
			invoice.ID, invoice.Reference, invoice.Status, invoice.DueOn, invoice.Total, invoice.Due, invoice.Currency,
		})
	}
	return output.Table([]string{"ID", "Reference", "Status", "Due date", "Total", "Outstanding", "Currency"}, rows)
}

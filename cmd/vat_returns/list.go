package vatreturns

import (
	"io"

	"github.com/ohheyrj/freeagent/freeagent"
	"github.com/ohheyrj/freeagent/internal/output"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "vat-returns",
	Short: "Inspect VAT returns",
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List VAT returns",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		asJSON, _ := cmd.Flags().GetBool("json")
		client, err := freeagent.NewClient()
		if err != nil {
			return err
		}
		returns, err := client.ListVATReturns()
		if err != nil {
			return err
		}
		if asJSON {
			if returns == nil {
				returns = []freeagent.VATReturn{}
			}
			return output.JSON(returns)
		}

		return renderVATReturnSummary(cmd.OutOrStdout(), returns)
	},
}

func init() {
	listCmd.Flags().Bool("json", false, "output as JSON")
	Cmd.AddCommand(listCmd)
}

func renderVATReturnSummary(out io.Writer, returns []freeagent.VATReturn) error {
	rows := make([][]string, 0, len(returns))
	for _, vat := range returns {
		if len(vat.Payments) == 0 {
			rows = append(rows, vatReturnRow(vat, freeagent.VATReturnPayment{}))
			continue
		}
		for _, payment := range vat.Payments {
			rows = append(rows, vatReturnRow(vat, payment))
		}
	}
	table := tablewriter.NewWriter(out)
	table.Header([]string{"Period start", "Period end", "Filing due", "Filing status", "Payment or refund", "Amount due", "Payment due", "Payment status"})
	if err := table.Bulk(rows); err != nil {
		return err
	}
	return table.Render()
}

func vatReturnRow(vat freeagent.VATReturn, payment freeagent.VATReturnPayment) []string {
	return []string{
		vat.PeriodStartsOn, vat.PeriodEndsOn, vat.FilingDueOn, vat.FilingStatus,
		payment.Label, payment.AmountDue, payment.DueOn, payment.Status,
	}
}

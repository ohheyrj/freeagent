package corporationtaxreturns

import (
	"github.com/ohheyrj/freeagent/freeagent"
	"github.com/ohheyrj/freeagent/internal/output"
	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "corporation-tax-returns",
	Short: "Inspect Corporation Tax returns",
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List Corporation Tax returns",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		asJSON, _ := cmd.Flags().GetBool("json")
		client, err := freeagent.NewClient()
		if err != nil {
			return err
		}
		returns, err := client.ListCorpTaxReturns()
		if err != nil {
			return err
		}
		if asJSON {
			if returns == nil {
				returns = []freeagent.CorpTaxReturn{}
			}
			return output.JSON(returns)
		}
		return printSummary(returns)
	},
}

var getCmd = &cobra.Command{
	Use:   "get <period-end-date>",
	Short: "Get a Corporation Tax return by its period-end date (YYYY-MM-DD)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		asJSON, _ := cmd.Flags().GetBool("json")
		client, err := freeagent.NewClient()
		if err != nil {
			return err
		}
		ret, err := client.GetCorpTaxReturn(args[0])
		if err != nil {
			return err
		}
		if asJSON {
			return output.JSON(ret)
		}
		return printSummary([]freeagent.CorpTaxReturn{ret})
	},
}

func init() {
	listCmd.Flags().Bool("json", false, "output as JSON")
	getCmd.Flags().Bool("json", false, "output as JSON")
	Cmd.AddCommand(listCmd, getCmd)
}

func printSummary(returns []freeagent.CorpTaxReturn) error {
	rows := make([][]string, 0, len(returns))
	for _, ret := range returns {
		rows = append(rows, []string{
			ret.PeriodStartsOn, ret.PeriodEndsOn, ret.FilingDueOn, ret.FilingStatus,
			ret.AmountDue, ret.PaymentDueOn, ret.PaymentStatus,
		})
	}
	return output.Table([]string{"Period start", "Period end", "Filing due", "Filing status", "Amount due", "Payment due", "Payment status"}, rows)
}

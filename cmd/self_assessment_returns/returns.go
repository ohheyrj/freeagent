package selfassessmentreturns

import (
	"github.com/ohheyrj/freeagent/freeagent"
	"github.com/ohheyrj/freeagent/internal/output"
	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "self-assessment-returns",
	Short: "Inspect your Self Assessment returns",
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List Self Assessment returns for the authenticated user",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		asJSON, _ := cmd.Flags().GetBool("json")
		client, err := freeagent.NewClient()
		if err != nil {
			return err
		}
		returns, err := client.ListCurrentUserSelfAssessmentReturns()
		if err != nil {
			return err
		}
		if asJSON {
			if returns == nil {
				returns = []freeagent.SelfAssessmentReturn{}
			}
			return output.JSON(returns)
		}
		return printSummary(returns)
	},
}

var getCmd = &cobra.Command{
	Use:   "get <period-end-date>",
	Short: "Get your Self Assessment return by its period-end date (YYYY-MM-DD)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		asJSON, _ := cmd.Flags().GetBool("json")
		client, err := freeagent.NewClient()
		if err != nil {
			return err
		}
		ret, err := client.GetCurrentUserSelfAssessmentReturn(args[0])
		if err != nil {
			return err
		}
		if asJSON {
			return output.JSON(ret)
		}
		return printSummary([]freeagent.SelfAssessmentReturn{ret})
	},
}

func init() {
	listCmd.Flags().Bool("json", false, "output as JSON")
	getCmd.Flags().Bool("json", false, "output as JSON")
	Cmd.AddCommand(listCmd, getCmd)
}

func printSummary(returns []freeagent.SelfAssessmentReturn) error {
	rows := make([][]string, 0, len(returns))
	for _, ret := range returns {
		if len(ret.Payments) == 0 {
			rows = append(rows, summaryRow(ret, freeagent.SelfAssessmentPayment{}))
			continue
		}
		for _, payment := range ret.Payments {
			rows = append(rows, summaryRow(ret, payment))
		}
	}
	return output.Table([]string{"Period start", "Period end", "Filing due", "Filing status", "Payment", "Amount due", "Payment due", "Payment status"}, rows)
}

func summaryRow(ret freeagent.SelfAssessmentReturn, payment freeagent.SelfAssessmentPayment) []string {
	return []string{
		ret.PeriodStartsOn, ret.PeriodEndsOn, ret.FilingDueOn, ret.FilingStatus,
		payment.Label, payment.AmountDue, payment.DueOn, payment.Status,
	}
}

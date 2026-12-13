package vatreturns

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/ohheyrj/freeagent/freeagent"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

func init() {
	Cmd.AddCommand(newGetCommand(func(periodEndsOn string) (freeagent.VATReturn, error) {
		client, err := freeagent.NewClient()
		if err != nil {
			return freeagent.VATReturn{}, err
		}
		return client.GetVATReturn(periodEndsOn)
	}))
}

func newGetCommand(getVATReturn func(string) (freeagent.VATReturn, error)) *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "get <period-end-date>",
		Short: "Get a VAT return by its period-end date (YYYY-MM-DD)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			vat, err := getVATReturn(args[0])
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if asJSON {
				enc := json.NewEncoder(out)
				enc.SetIndent("", "  ")
				return enc.Encode(vat)
			}
			if err := renderVATReturnSummary(out, []freeagent.VATReturn{vat}); err != nil {
				return err
			}
			if _, err := fmt.Fprintln(out); err != nil {
				return err
			}
			if vat.Breakdown == nil || len(vat.Breakdown.Rows) == 0 {
				_, err := fmt.Fprintf(out, "No VAT breakdown returned for the period ending %s.\n", args[0])
				return err
			}
			if title := vat.Breakdown.Title; title != "" {
				if _, err := fmt.Fprintln(out, title); err != nil {
					return err
				}
			}
			rows := make([][]string, 0, len(vat.Breakdown.Rows))
			for _, row := range vat.Breakdown.Rows {
				rows = append(rows, []string{strconv.Itoa(row.BoxNumber), row.Title, row.Value})
			}
			table := tablewriter.NewWriter(out)
			table.Header([]string{"Box", "Description", "Value"})
			if err := table.Bulk(rows); err != nil {
				return err
			}
			return table.Render()
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "output as JSON")
	return cmd
}

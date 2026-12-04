package invoices

import (
	api "github.com/ohheyrj/freeagent/freeagent"
	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "invoices",
	Short: "Manage invoices",
}

func init() {
	Cmd.AddCommand(newCreateCommand(api.NewClient))
}

package cmd

import (
	"github.com/spf13/cobra"

	"github.com/ohheyrj/freeagent/cmd/auth"
	bankaccounts "github.com/ohheyrj/freeagent/cmd/bank_accounts"
	"github.com/ohheyrj/freeagent/cmd/categories"
	corporationtaxreturns "github.com/ohheyrj/freeagent/cmd/corporation_tax_returns"
	"github.com/ohheyrj/freeagent/cmd/invoices"
	"github.com/ohheyrj/freeagent/cmd/projects"
	selfassessmentreturns "github.com/ohheyrj/freeagent/cmd/self_assessment_returns"
	"github.com/ohheyrj/freeagent/cmd/tasks"
	"github.com/ohheyrj/freeagent/cmd/timeslips"
	"github.com/ohheyrj/freeagent/cmd/users"
	vatreturns "github.com/ohheyrj/freeagent/cmd/vat_returns"
)

// version is set at build time via -ldflags "-X github.com/ohheyrj/freeagent/cmd.version=..."
var version = "dev"

var rootCmd = &cobra.Command{
	Use:     "freeagent",
	Short:   "FreeAgent CLI",
	Version: version,
}

func init() {
	rootCmd.AddCommand(auth.Cmd)
	rootCmd.AddCommand(bankaccounts.Cmd)
	rootCmd.AddCommand(invoices.Cmd)
	rootCmd.AddCommand(projects.Cmd)
	rootCmd.AddCommand(tasks.Cmd)
	rootCmd.AddCommand(users.Cmd)
	rootCmd.AddCommand(timeslips.Cmd)
	rootCmd.AddCommand(categories.Cmd)
	rootCmd.AddCommand(selfassessmentreturns.Cmd)
	rootCmd.AddCommand(corporationtaxreturns.Cmd)
	rootCmd.AddCommand(vatreturns.Cmd)
}

func Execute() error {
	return rootCmd.Execute()
}

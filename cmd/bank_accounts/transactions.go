package bankaccounts

import (
	"fmt"
	"os"
	"path"
	"time"

	"github.com/briandowns/spinner"
	"github.com/spf13/cobra"

	"github.com/ohheyrj/freeagent/freeagent"
	"github.com/ohheyrj/freeagent/internal/api"
	"github.com/ohheyrj/freeagent/internal/output"
)

var validTransactionViews = map[string]bool{
	"all":               true,
	"unexplained":       true,
	"explained":         true,
	"manual":            true,
	"imported":          true,
	"marked_for_review": true,
}

var transactionsCmd = &cobra.Command{
	Use:   "transactions",
	Short: "List transactions for a bank account",
	RunE: func(cmd *cobra.Command, args []string) error {
		accountID, _ := cmd.Flags().GetString("account")
		if accountID == "" {
			return fmt.Errorf("--account is required")
		}
		view, _ := cmd.Flags().GetString("view")
		fromDate, _ := cmd.Flags().GetString("from")
		toDate, _ := cmd.Flags().GetString("to")
		asJSON, _ := cmd.Flags().GetBool("json")

		client, err := freeagent.NewClient()
		if err != nil {
			return err
		}
		return listBankTransactions(client, accountID, view, fromDate, toDate, asJSON)
	},
}

func init() {
	transactionsCmd.Flags().String("account", "", "bank account ID (required)")
	transactionsCmd.Flags().String("view", "", "filter: all|unexplained|explained|manual|imported|marked_for_review")
	transactionsCmd.Flags().String("from", "", "from date (YYYY-MM-DD)")
	transactionsCmd.Flags().String("to", "", "to date (YYYY-MM-DD)")
	transactionsCmd.Flags().Bool("json", false, "output as JSON")
	Cmd.AddCommand(transactionsCmd)
}

func listBankTransactions(c *freeagent.Client, accountID, view, fromDate, toDate string, asJSON bool) error {
	if view != "" && !validTransactionViews[view] {
		return fmt.Errorf("invalid view %q (must be all, unexplained, explained, manual, imported or marked_for_review)", view)
	}

	s := spinner.New(spinner.CharSets[11], 100*time.Millisecond, spinner.WithWriter(os.Stderr))
	s.Suffix = " Fetching transactions..."
	s.Start()

	transactions, err := api.ListBankTransactions(c, accountID, view, fromDate, toDate)
	if err != nil {
		s.Stop()
		return err
	}

	s.Suffix = " Fetching attachments..."

	attachments, err := api.FetchAttachmentMap(c, accountID)
	s.Stop()
	if err != nil {
		return err
	}

	type transactionOut struct {
		ID            string `json:"id"`
		DatedOn       string `json:"dated_on"`
		Description   string `json:"description"`
		Amount        string `json:"amount"`
		HasAttachment bool   `json:"has_attachment"`
		IsManual      bool   `json:"is_manual"`
	}

	out := make([]transactionOut, 0, len(transactions))
	for _, t := range transactions {
		out = append(out, transactionOut{
			ID:            path.Base(t.URL),
			DatedOn:       t.DatedOn,
			Description:   t.Description,
			Amount:        t.Amount,
			HasAttachment: attachments[t.URL] || len(t.Attachments) > 0,
			IsManual:      t.IsManual,
		})
	}

	if asJSON {
		return output.JSON(out)
	}

	rows := make([][]string, 0, len(out))
	for _, t := range out {
		attachment := "✗"
		if t.HasAttachment {
			attachment = "✓"
		}
		manual := "✗"
		if t.IsManual {
			manual = "✓"
		}
		rows = append(rows, []string{
			t.ID,
			t.DatedOn,
			t.Description,
			t.Amount,
			attachment,
			manual,
		})
	}
	return output.Table([]string{"ID", "Date", "Description", "Amount", "Attachment", "Manual"}, rows)
}

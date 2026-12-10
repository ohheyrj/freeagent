package bankaccounts

import (
	"encoding/json"
	"fmt"
	"math/big"
	"regexp"
	"strings"

	"github.com/ohheyrj/freeagent/freeagent"
	"github.com/spf13/cobra"
)

func init() {
	Cmd.AddCommand(newExplainCommand(freeagent.NewClient))
}

func newExplainCommand(newClient func() (*freeagent.Client, error)) *cobra.Command {
	var transactionID, category, description string
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "explain",
		Short: "Categorize an existing bank transaction",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !regexp.MustCompile(`^[1-9][0-9]*$`).MatchString(transactionID) {
				return fmt.Errorf("--transaction must be a positive numeric bank transaction ID")
			}
			if strings.TrimSpace(category) == "" {
				return fmt.Errorf("--category is required")
			}
			if strings.TrimSpace(description) == "" {
				return fmt.Errorf("--description is required")
			}

			client, err := newClient()
			if err != nil {
				return err
			}
			categories, err := client.ListCategories(freeagent.ListCategoriesOptions{})
			if err != nil {
				return fmt.Errorf("list categories: %w", err)
			}

			code := strings.TrimSpace(category)
			var categoryURL string
			for _, group := range [][]freeagent.Category{
				categories.AdminExpenses, categories.CostOfSales,
				categories.Income, categories.General,
			} {
				for _, item := range group {
					if item.NominalCode == code {
						categoryURL = item.URL
						break
					}
				}
				if categoryURL != "" {
					break
				}
			}
			if categoryURL == "" {
				return fmt.Errorf("no category URL found for nominal code %q", code)
			}

			transaction, err := client.GetBankTransaction(transactionID)
			if err != nil {
				return fmt.Errorf("get bank transaction: %w", err)
			}
			amount, ok := new(big.Rat).SetString(transaction.Amount)
			if !ok || amount.Sign() >= 0 {
				return fmt.Errorf("transaction %s is not an outgoing payment", transactionID)
			}

			unexplained, ok := new(big.Rat).SetString(transaction.UnexplainedAmount)
			if !ok || unexplained.Cmp(amount) != 0 {
				return fmt.Errorf("transaction %s is not fully unexplained", transactionID)
			}

			payload := struct {
				Explanation freeagent.CreateBankTransactionExplanationOptions `json:"bank_transaction_explanation"`
			}{
				Explanation: freeagent.CreateBankTransactionExplanationOptions{
					BankTransactionURL: strings.TrimRight(freeagent.BaseURL, "/") + "/bank_transactions/" + transactionID,
					CategoryURL:        categoryURL,
					DatedOn:            transaction.DatedOn,
					GrossValue:         transaction.Amount,
					Description:        description,
				},
			}
			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetIndent("", "  ")
			if dryRun {
				return enc.Encode(payload)
			}

			created, err := client.CreateBankTransactionExplanation(payload.Explanation)
			if err != nil {
				return err
			}
			if created.URL == "" {
				return fmt.Errorf("FreeAgent returned no explanation URL; check the transaction before retrying")
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Created explanation %s\n", created.URL)
			return err
		},
	}
	cmd.Flags().StringVar(&transactionID, "transaction", "", "bank transaction ID")
	cmd.Flags().StringVar(&category, "category", "", "category nominal code")
	cmd.Flags().StringVar(&description, "description", "", "explanation description")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print the payload without creating an explanation")
	return cmd
}

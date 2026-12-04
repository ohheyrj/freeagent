package bankaccounts

import (
	"fmt"
	"path"

	"github.com/spf13/cobra"

	"github.com/ohheyrj/freeagent/freeagent"
	"github.com/ohheyrj/freeagent/internal/api"
	"github.com/ohheyrj/freeagent/internal/output"
)

var accountTypeNames = map[string]string{
	"StandardBankAccount":     "Bank Account",
	"CreditCardAccount":       "Credit Card",
	"EcommerceAccount":        "Ecommerce",
	"RentalStatementAccount":  "Rental Statement",
	"AmazonSellerBankAccount": "Amazon Seller",
	"GocardlessBankAccount":   "GoCardless",
	"PaypalClassicAccount":    "PayPal",
	"Paypal::CurrencyAccount": "PayPal Currency",
	"StripeBankAccount":       "Stripe",
}

func friendlyType(t string) string {
	if name, ok := accountTypeNames[t]; ok {
		return name
	}
	return t
}

var validViews = map[string]bool{
	"standard_bank_accounts": true,
	"credit_card_accounts":   true,
	"paypal_accounts":        true,
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List bank accounts",
	RunE: func(cmd *cobra.Command, args []string) error {
		view, _ := cmd.Flags().GetString("view")
		asJSON, _ := cmd.Flags().GetBool("json")
		all, _ := cmd.Flags().GetBool("all")
		client, err := freeagent.NewClient()
		if err != nil {
			return err
		}
		return listBankAccounts(client, view, asJSON, all)
	},
}

func init() {
	listCmd.Flags().String("view", "", "filter: standard_bank_accounts|credit_card_accounts|paypal_accounts")
	listCmd.Flags().Bool("json", false, "output as JSON")
	listCmd.Flags().Bool("all", false, "include hidden accounts")
	Cmd.AddCommand(listCmd)
}

func listBankAccounts(c *freeagent.Client, view string, asJSON bool, all bool) error {
	if view != "" && !validViews[view] {
		return fmt.Errorf("invalid view %q (must be standard_bank_accounts, credit_card_accounts or paypal_accounts)", view)
	}

	accounts, err := api.ListBankAccounts(c, view)
	if err != nil {
		return err
	}

	if !all {
		filtered := accounts[:0]
		for _, a := range accounts {
			if a.Status != "hidden" {
				filtered = append(filtered, a)
			}
		}
		accounts = filtered
	}

	type bankAccountOut struct {
		ID             string `json:"id"`
		Name           string `json:"name"`
		Type           string `json:"type"`
		Currency       string `json:"currency"`
		Active         bool   `json:"active"`
		CurrentBalance string `json:"current_balance"`
		IsPersonal     bool   `json:"is_personal"`
		IsPrimary      bool   `json:"is_primary"`
	}

	out := make([]bankAccountOut, 0, len(accounts))
	for _, a := range accounts {
		out = append(out, bankAccountOut{
			ID:             path.Base(a.URL),
			Name:           a.Name,
			Type:           friendlyType(a.Type),
			Currency:       a.Currency,
			Active:         a.Status == "active",
			CurrentBalance: a.CurrentBalance,
			IsPersonal:     a.IsPersonal,
			IsPrimary:      a.IsPrimary,
		})
	}

	if asJSON {
		return output.JSON(out)
	}

	rows := make([][]string, 0, len(out))
	for _, a := range out {
		active := "✗"
		if a.Active {
			active = "✓"
		}
		personal := "✗"
		if a.IsPersonal {
			personal = "✓"
		}
		primary := "✗"
		if a.IsPrimary {
			primary = "✓"
		}
		rows = append(rows, []string{
			a.ID,
			a.Name,
			a.Type,
			a.Currency,
			active,
			a.CurrentBalance,
			personal,
			primary,
		})
	}
	return output.Table([]string{"ID", "Name", "Type", "Currency", "Active", "Balance", "Personal", "Primary"}, rows)
}

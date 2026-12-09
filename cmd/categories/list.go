package categories

import (
	"fmt"
	api "github.com/ohheyrj/freeagent/freeagent"
	"github.com/ohheyrj/freeagent/internal/output"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List categories",
	RunE: func(cmd *cobra.Command, args []string) error {
		subAccounts, _ := cmd.Flags().GetBool("sub-accounts")
		group, _ := cmd.Flags().GetString("group")
		asJSON, _ := cmd.Flags().GetBool("json")

		switch group {
		case "all", "admin_expenses", "cost_of_sales", "income", "general":
		default:
			return fmt.Errorf("invalid group %q: want all, admin_expenses, cost_of_sales, income, or general", group)
		}

		client, err := api.NewClient()
		if err != nil {
			return err
		}
		return listCategories(client, subAccounts, group, asJSON)
	},
}

func init() {
	listCmd.Flags().Bool("json", false, "output as JSON")
	listCmd.Flags().String("group", "all", "output only a selected group, can be admin_expenses, cost_of_sales, income, or general")
	listCmd.Flags().Bool("sub-accounts", false, "show subaccounts instead of their parent accounts where available")
	Cmd.AddCommand(listCmd)
}

func listCategories(c *api.Client, subAccounts bool, group string, asJSON bool) error {
	categories, err := c.ListCategories(api.ListCategoriesOptions{
		IncludeSubAccounts: subAccounts,
	})
	if err != nil {
		return err
	}

	switch group {
	case "admin_expenses":
		categories = api.CategoryList{AdminExpenses: categories.AdminExpenses}
	case "cost_of_sales":
		categories = api.CategoryList{CostOfSales: categories.CostOfSales}
	case "income":
		categories = api.CategoryList{Income: categories.Income}
	case "general":
		categories = api.CategoryList{General: categories.General}
	}

	if asJSON {
		return output.JSON(categories)
	}

	groups := []struct {
		name  string
		items []api.Category
	}{
		{"Admin expenses", categories.AdminExpenses},
		{"Cost of sales", categories.CostOfSales},
		{"Income", categories.Income},
		{"General", categories.General},
	}

	var rows [][]string

	for _, group := range groups {
		for _, category := range group.items {
			rows = append(rows, []string{
				group.name, category.NominalCode, category.Description,
			})
		}
	}
	return output.Table([]string{"Group", "Nominal code", "Description"}, rows)
}

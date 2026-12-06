package timeslips

import (
	"fmt"
	"path"
	"strconv"

	"github.com/spf13/cobra"

	api "github.com/ohheyrj/freeagent/freeagent"
	"github.com/ohheyrj/freeagent/internal/output"
)

var updateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update an existing timeslip",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		if _, err := strconv.Atoi(id); err != nil {
			return fmt.Errorf("invalid timeslip ID %q: must be numeric", id)
		}

		asJSON, _ := cmd.Flags().GetBool("json")
		client, err := api.NewClient()
		if err != nil {
			return err
		}
		return updateTimeslip(client, id, cmd, asJSON)
	},
}

func init() {
	updateCmd.Flags().String("user", "", "change user ID")
	updateCmd.Flags().String("project", "", "change project ID")
	updateCmd.Flags().String("task", "", "change task ID")
	updateCmd.Flags().String("hours", "", "change hours worked, e.g. 2 or 1.5")
	updateCmd.Flags().String("date", "", "change date (YYYY-MM-DD)")
	updateCmd.Flags().String("comment", "", "change comment")
	updateCmd.Flags().Bool("json", false, "output as JSON")

	updateCmd.MarkFlagsOneRequired(
		"user", "project", "task", "hours", "date", "comment",
	)

	Cmd.AddCommand(updateCmd)
}

func updateTimeslip(c *api.Client, id string, cmd *cobra.Command, asJSON bool) error {
	changedFlag := func(name string) *string {
		if !cmd.Flags().Changed(name) {
			return nil
		}
		value, _ := cmd.Flags().GetString(name)
		return &value
	}

	timeslip, err := c.UpdateTimeslip(id, api.UpdateTimeslipOptions{
		UserID:    changedFlag("user"),
		ProjectID: changedFlag("project"),
		TaskID:    changedFlag("task"),
		DatedOn:   changedFlag("date"),
		Hours:     changedFlag("hours"),
		Comment:   changedFlag("comment"),
	})
	if err != nil {
		return err
	}

	rid := path.Base(timeslip.URL)

	if asJSON {
		return output.JSON(map[string]string{
			"id":       rid,
			"dated_on": timeslip.DatedOn,
			"hours":    timeslip.Hours,
		})
	}

	fmt.Printf("Updated timeslip %s (%sh on %s)\n", rid, timeslip.Hours, timeslip.DatedOn)
	return nil
}

package timeslips

import (
	"path"

	"github.com/spf13/cobra"

	api "github.com/ohheyrj/freeagent/freeagent"
	"github.com/ohheyrj/freeagent/internal/output"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List timeslips",
	RunE: func(cmd *cobra.Command, args []string) error {
		var opts api.ListTimeslipsOptions
		opts.View, _ = cmd.Flags().GetString("view")
		opts.UserID, _ = cmd.Flags().GetString("user")
		opts.ProjectID, _ = cmd.Flags().GetString("project")
		opts.TaskID, _ = cmd.Flags().GetString("task")
		opts.FromDate, _ = cmd.Flags().GetString("from")
		opts.ToDate, _ = cmd.Flags().GetString("to")
		asJSON, _ := cmd.Flags().GetBool("json")
		client, err := api.NewClient()
		if err != nil {
			return err
		}
		return listTimeslips(client, opts, asJSON)
	},
}

func init() {
	listCmd.Flags().String("view", "", "filter: all|unbilled|running")
	listCmd.Flags().String("user", "", "filter by user ID")
	listCmd.Flags().String("project", "", "filter by project ID")
	listCmd.Flags().String("task", "", "filter by task ID")
	listCmd.Flags().String("from", "", "from date (YYYY-MM-DD)")
	listCmd.Flags().String("to", "", "to date (YYYY-MM-DD)")
	listCmd.Flags().Bool("json", false, "output as JSON")
	Cmd.AddCommand(listCmd)
}

func listTimeslips(c *api.Client, opts api.ListTimeslipsOptions, asJSON bool) error {
	timeslips, err := c.ListTimeslips(opts)
	if err != nil {
		return err
	}

	projectNames, err := api.FetchProjectNames(c)
	if err != nil {
		return err
	}
	userNames, err := api.FetchUserNames(c)
	if err != nil {
		return err
	}
	taskNames, err := api.FetchTaskNames(c)
	if err != nil {
		return err
	}

	type timeslipOut struct {
		ID          string `json:"id"`
		UserID      string `json:"user_id"`
		UserName    string `json:"user_name"`
		ProjectID   string `json:"project_id"`
		ProjectName string `json:"project_name"`
		TaskID      string `json:"task_id"`
		TaskName    string `json:"task_name"`
		DatedOn     string `json:"dated_on"`
		Hours       string `json:"hours"`
		InvoiceID   string `json:"invoice_id"`
		InvoiceURL  string `json:"invoice_url"`
	}

	out := make([]timeslipOut, 0, len(timeslips))
	for _, t := range timeslips {
		invoiceID := ""
		if t.InvoiceURL != "" {
			invoiceID = path.Base(t.InvoiceURL)
		}
		out = append(out, timeslipOut{
			ID:          path.Base(t.URL),
			UserID:      path.Base(t.UserURL),
			UserName:    userNames[t.UserURL],
			ProjectID:   path.Base(t.ProjectURL),
			ProjectName: projectNames[t.ProjectURL],
			TaskID:      path.Base(t.TaskURL),
			TaskName:    taskNames[t.TaskURL],
			DatedOn:     t.DatedOn,
			Hours:       t.Hours,
			InvoiceID:   invoiceID,
			InvoiceURL:  t.InvoiceURL,
		})
	}

	if asJSON {
		return output.JSON(out)
	}

	rows := make([][]string, 0, len(out))
	for _, t := range out {
		rows = append(rows, []string{
			t.ID,
			t.UserID,
			t.UserName,
			t.ProjectID,
			t.ProjectName,
			t.TaskID,
			t.TaskName,
			t.DatedOn,
			t.Hours,
			t.InvoiceID,
		})
	}
	return output.Table([]string{"ID", "User ID", "User Name", "Project ID", "Project Name", "Task ID", "Task Name", "Dated On", "Hours", "Invoice ID"}, rows)
}

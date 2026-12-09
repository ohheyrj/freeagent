package invoices

import (
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"strings"
	"time"

	api "github.com/ohheyrj/freeagent/freeagent"
	"github.com/spf13/cobra"
)

var timeslipGrouping = map[string]string{
	"single":   "billed_grouped_by_single_timeslip",
	"separate": "billed_grouped_by_timeslip",
	"task":     "billed_grouped_by_timeslip_task",
	"date":     "billed_grouped_by_timeslip_date",
}

type createOptions struct {
	project, date, currency, reference, comments, grouping string
	terms                                                  int
	asJSON, dryRun                                         bool
}

func newCreateCommand(newClient func() (*api.Client, error)) *cobra.Command {
	var opts createOptions
	cmd := &cobra.Command{
		Use:     "create",
		Aliases: []string{"add"},
		Short:   "Create a draft invoice from a project's unbilled timeslips",
		Long: "Create a draft invoice using the project's contact and currency.\n" +
			"Includes unbilled timeslips on one line by default; excludes expenses and estimates.\n" +
			"The invoice date is not a timeslip date filter. This command does not send the invoice.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !regexp.MustCompile(`^[0-9]+$`).MatchString(opts.project) || strings.TrimLeft(opts.project, "0") == "" {
				return fmt.Errorf("--project must be a positive numeric project ID")
			}
			date := opts.date
			if date == "" {
				date = time.Now().Format(time.DateOnly)
			}
			if _, err := time.Parse(time.DateOnly, date); err != nil {
				return fmt.Errorf("--date must be a valid date in YYYY-MM-DD format")
			}
			if opts.terms < 0 {
				return fmt.Errorf("--payment-terms must be zero or greater")
			}
			grouping, ok := timeslipGrouping[opts.grouping]
			if !ok {
				return fmt.Errorf("--include-timeslips must be single, separate, task, or date")
			}
			currency := strings.ToUpper(opts.currency)
			if currency != "" && !regexp.MustCompile(`^[A-Z]{3}$`).MatchString(currency) {
				return fmt.Errorf("--currency must be a three-letter currency code")
			}
			client, err := newClient()
			if err != nil {
				return err
			}
			projectURL := strings.TrimRight(api.BaseURL, "/") + "/projects/" + opts.project
			project, err := client.GetProject(opts.project)
			if err != nil {
				return err
			}

			if project.ContactURL == "" {
				return fmt.Errorf("project %s has no contact", opts.project)
			}
			if currency == "" {
				currency = project.Currency
			}
			if currency == "" {
				return fmt.Errorf("project %s has no currency; specify --currency", opts.project)
			}
			input := api.CreateInvoiceOptions{
				Contact: project.ContactURL, Project: projectURL,
				DatedOn: date, PaymentTermsInDays: opts.terms, Currency: currency,
				Reference: opts.reference, Comments: opts.comments, IncludeTimeslips: grouping,
			}
			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetIndent("", "  ")
			if opts.dryRun {
				return enc.Encode(struct {
					Invoice api.CreateInvoiceOptions `json:"invoice"`
				}{Invoice: input})
			}
			
			invoice, err := client.CreateInvoice(input)
			if err != nil {
				return err
			}

			invoiceURL, _ := invoice["url"].(string)
			if invoiceURL == "" {
				return fmt.Errorf("invoice creation returned no invoice URL; check FreeAgent before retrying")
			}
			id := path.Base(invoiceURL)
			if opts.asJSON {
				invoice["id"] = id
				return enc.Encode(invoice)
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Created invoice %s (reference %v, status %v): %v %v\n",
				id, invoice["reference"], invoice["status"], invoice["total_value"], invoice["currency"])
			return err
		},
	}
	cmd.Flags().StringVar(&opts.project, "project", "", "project ID (uses its contact and currency)")
	cmd.Flags().StringVar(&opts.date, "date", "", "invoice date (YYYY-MM-DD, defaults to today; does not filter timeslips)")
	cmd.Flags().IntVar(&opts.terms, "payment-terms", 30, "payment terms in days (0 means due on receipt)")
	cmd.Flags().StringVar(&opts.currency, "currency", "", "currency code (defaults to project currency)")
	cmd.Flags().StringVar(&opts.reference, "reference", "", "invoice reference (defaults to FreeAgent's next reference)")
	cmd.Flags().StringVar(&opts.comments, "comments", "", "additional text at the bottom of the invoice")
	cmd.Flags().StringVar(&opts.grouping, "include-timeslips", "single", "group unbilled timeslips: single|separate|task|date")
	cmd.Flags().BoolVar(&opts.asJSON, "json", false, "output the created invoice as JSON")
	cmd.Flags().BoolVar(&opts.dryRun, "dry-run", false, "fetch project and print request JSON without creating an invoice")
	_ = cmd.MarkFlagRequired("project")
	return cmd
}

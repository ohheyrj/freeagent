package bankaccounts

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/ohheyrj/freeagent/freeagent"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

func init() {
	Cmd.AddCommand(newExplanationAttachmentsCommand(freeagent.NewClient))
}

func newExplanationAttachmentsCommand(newClient func() (*freeagent.Client, error)) *cobra.Command {
	var explanationID string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "explanation-attachments",
		Short: "List attachments for a bank transaction explanation",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(explanationID) == "" {
				return fmt.Errorf("--explanation is required")
			}
			client, err := newClient()
			if err != nil {
				return err
			}
			attachments, err := client.ListBankTransactionExplanationAttachments(explanationID)
			if err != nil {
				return err
			}
			if asJSON {
				if attachments == nil {
					attachments = []freeagent.BankTransactionExplanationAttachment{}
				}
				enc := json.NewEncoder(cmd.OutOrStdout())
				enc.SetIndent("", "  ")
				return enc.Encode(attachments)
			}

			rows := make([][]string, 0, len(attachments))
			for _, attachment := range attachments {
				rows = append(rows, []string{
					attachment.FileName,
					attachment.ContentType,
					strconv.Itoa(attachment.FileSize),
					attachment.Description,
				})
			}

			table := tablewriter.NewWriter(cmd.OutOrStdout())
			table.Header([]string{"Filename", "Content type", "Size (bytes)", "Description"})
			if err := table.Bulk(rows); err != nil {
				return err
			}
			return table.Render()
		},
	}
	cmd.Flags().StringVar(&explanationID, "explanation", "", "explanation ID (required)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "output as JSON")
	return cmd
}

package cmd

import (
	"fmt"

	"github.com/praneethravuri/agent-tools/internal/output"
	"github.com/praneethravuri/agent-tools/internal/registry"
	"github.com/spf13/cobra"
)

func newListCmd(reg *registry.Registry) *cobra.Command {
	var category, status string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List catalogued tools",
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts := registry.ListOptions{Category: category}
			if status != "" {
				opts.Status = registry.Status(status)
				if opts.Status != registry.StatusImplemented && opts.Status != registry.StatusStub {
					return fmt.Errorf("status must be implemented or stub")
				}
			}
			items := reg.List(opts)
			total, implemented := reg.Count()

			jsonOut, _ := cmd.Flags().GetBool("json")
			if jsonOut {
				return output.WriteOK(cmd.OutOrStdout(), map[string]any{
					"count":       len(items),
					"total":       total,
					"implemented": implemented,
					"tools":       items,
				})
			}

			quiet, _ := cmd.Flags().GetBool("quiet")
			if !quiet {
				fmt.Fprintf(cmd.OutOrStdout(), "%d tools (%d implemented / %d total)\n", len(items), implemented, total)
			}
			for _, t := range items {
				fmt.Fprintf(cmd.OutOrStdout(), "%-28s %-12s %-12s %s\n", t.ID, t.Category, t.Status, t.Name)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&category, "category", "", "filter by category")
	cmd.Flags().StringVar(&status, "status", "", "filter by status: implemented|stub")
	return cmd
}

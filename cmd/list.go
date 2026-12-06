package cmd

import (
	"fmt"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/spf13/cobra"
)

func newListCmd(reg *registry.Registry) *cobra.Command {
	var category, status string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List catalogued tools",
		RunE: respond(func(cmd *cobra.Command, _ []string) (any, error) {
			opts := registry.ListOptions{Category: category}
			if status != "" {
				opts.Status = registry.Status(status)
				if opts.Status != registry.StatusImplemented &&
					opts.Status != registry.StatusStub &&
					opts.Status != registry.StatusUnavailable {
					return nil, fmt.Errorf("status must be implemented, stub, or unavailable")
				}
			}
			items := reg.List(opts)
			total, implemented := reg.Count()

			if jsonEnabled(cmd) {
				return map[string]any{
					"count":       len(items),
					"total":       total,
					"implemented": implemented,
					"tools":       items,
				}, nil
			}

			quiet, _ := cmd.Flags().GetBool("quiet")
			if !quiet {
				fmt.Fprintf(cmd.OutOrStdout(), "%d tools (%d implemented / %d total)\n", len(items), implemented, total)
			}
			for _, t := range items {
				fmt.Fprintf(cmd.OutOrStdout(), "%-28s %-12s %-12s %s\n", t.ID, t.Category, t.Status, t.Name)
			}
			return nil, nil
		}),
	}

	cmd.Flags().StringVar(&category, "category", "", "filter by category")
	cmd.Flags().StringVar(&status, "status", "", "filter by status: implemented|stub|unavailable")
	return cmd
}

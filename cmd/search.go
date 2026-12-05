package cmd

import (
	"fmt"

	"github.com/praneethravuri/agent-tools/internal/output"
	"github.com/praneethravuri/agent-tools/internal/registry"
	"github.com/spf13/cobra"
)

func newSearchCmd(reg *registry.Registry) *cobra.Command {
	return &cobra.Command{
		Use:   "search <query>",
		Short: "Search tools by id, name, description, or category",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := args[0]
			items := reg.Search(query)
			jsonOut, _ := cmd.Flags().GetBool("json")
			if jsonOut {
				return output.WriteOK(cmd.OutOrStdout(), map[string]any{
					"query": query,
					"count": len(items),
					"tools": items,
				})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%d matches for %q\n", len(items), query)
			for _, t := range items {
				fmt.Fprintf(cmd.OutOrStdout(), "%-28s %-12s %-12s %s\n", t.ID, t.Category, t.Status, t.Name)
			}
			return nil
		},
	}
}

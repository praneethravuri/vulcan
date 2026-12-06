package cmd

import (
	"fmt"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/spf13/cobra"
)

func newSearchCmd(reg *registry.Registry) *cobra.Command {
	return &cobra.Command{
		Use:   "search <query>",
		Short: "Search tools by id, name, description, or category",
		Args:  cobra.MinimumNArgs(1),
		RunE: respond(func(cmd *cobra.Command, args []string) (any, error) {
			query := args[0]
			items := reg.Search(query)
			if jsonEnabled(cmd) {
				return map[string]any{
					"query": query,
					"count": len(items),
					"tools": items,
				}, nil
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%d matches for %q\n", len(items), query)
			for _, t := range items {
				fmt.Fprintf(cmd.OutOrStdout(), "%-28s %-12s %-12s %s\n", t.ID, t.Category, t.Status, t.Name)
			}
			return nil, nil
		}),
	}
}

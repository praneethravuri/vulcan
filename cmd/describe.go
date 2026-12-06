package cmd

import (
	"fmt"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/spf13/cobra"
)

func newDescribeCmd(reg *registry.Registry) *cobra.Command {
	return &cobra.Command{
		Use:   "describe <tool-id>",
		Short: "Show metadata for one tool",
		Args:  cobra.ExactArgs(1),
		RunE: respond(func(cmd *cobra.Command, args []string) (any, error) {
			id := args[0]
			t, ok := reg.Get(id)
			if !ok {
				return nil, notFound(id)
			}
			info := t.Info()
			if jsonEnabled(cmd) {
				return struct {
					registry.Info
					Options []registry.Option `json:"options"`
				}{Info: info, Options: append([]registry.Option{}, t.Options...)}, nil
			}
			fmt.Fprintf(cmd.OutOrStdout(), "id:          %s\n", info.ID)
			fmt.Fprintf(cmd.OutOrStdout(), "name:        %s\n", info.Name)
			fmt.Fprintf(cmd.OutOrStdout(), "category:    %s\n", info.Category)
			fmt.Fprintf(cmd.OutOrStdout(), "categories:  %v\n", info.Categories)
			fmt.Fprintf(cmd.OutOrStdout(), "status:      %s\n", info.Status)
			fmt.Fprintf(cmd.OutOrStdout(), "description: %s\n", info.Description)
			if len(t.Options) > 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "options:")
				for _, op := range t.Options {
					fmt.Fprintf(cmd.OutOrStdout(), "  --%s (%s)  %s", op.Name, op.Type, op.Help)
					if op.Default != nil && op.Default != "" {
						fmt.Fprintf(cmd.OutOrStdout(), " (default %v)", op.Default)
					}
					fmt.Fprintln(cmd.OutOrStdout())
				}
			}
			return nil, nil
		}),
	}
}

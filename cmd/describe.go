package cmd

import (
	"fmt"

	"github.com/praneethravuri/agent-tools/internal/output"
	"github.com/praneethravuri/agent-tools/internal/registry"
	"github.com/spf13/cobra"
)

func newDescribeCmd(reg *registry.Registry) *cobra.Command {
	return &cobra.Command{
		Use:   "describe <tool-id>",
		Short: "Show metadata for one tool",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := args[0]
			t, ok := reg.Get(id)
			if !ok {
				jsonOut, _ := cmd.Flags().GetBool("json")
				if jsonOut {
					return output.WriteErr(cmd.OutOrStdout(), output.Error{
						Code:    "not_found",
						Message: fmt.Sprintf("unknown tool id %q", id),
						Tool:    id,
					})
				}
				return fmt.Errorf("unknown tool id %q", id)
			}
			info := t.Info()
			jsonOut, _ := cmd.Flags().GetBool("json")
			if jsonOut {
				return output.WriteOK(cmd.OutOrStdout(), info)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "id:          %s\n", info.ID)
			fmt.Fprintf(cmd.OutOrStdout(), "name:        %s\n", info.Name)
			fmt.Fprintf(cmd.OutOrStdout(), "category:    %s\n", info.Category)
			fmt.Fprintf(cmd.OutOrStdout(), "categories:  %v\n", info.Categories)
			fmt.Fprintf(cmd.OutOrStdout(), "status:      %s\n", info.Status)
			fmt.Fprintf(cmd.OutOrStdout(), "description: %s\n", info.Description)
			return nil
		},
	}
}

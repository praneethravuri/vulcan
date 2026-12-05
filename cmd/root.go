package cmd

import (
	"fmt"

	"github.com/praneethravuri/agent-tools/internal/catalog"
	"github.com/praneethravuri/agent-tools/internal/registry"
	"github.com/praneethravuri/agent-tools/internal/tools"
	"github.com/spf13/cobra"
)

// Version is set via -ldflags at build time.
var Version = "0.1.0"

// NewRoot builds the at command tree.
func NewRoot() (*cobra.Command, *registry.Registry, error) {
	file, err := catalog.Load()
	if err != nil {
		return nil, nil, err
	}
	reg := registry.New(file)
	tools.RegisterAll(reg)

	root := &cobra.Command{
		Use:   "at",
		Short: "Local utility tools for agents, humans, and harnesses",
		Long: `at exposes a catalog of local utility tools as a CLI.

Tool ids are stable kebab-case slugs (e.g. json-formatter). The registry lists
all catalogued tools; unimplemented ones return a structured stub error.`,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.PersistentFlags().Bool("json", false, "emit at.v1 JSON envelopes")
	root.PersistentFlags().Bool("quiet", false, "suppress non-essential human output")

	root.AddCommand(newListCmd(reg))
	root.AddCommand(newSearchCmd(reg))
	root.AddCommand(newDescribeCmd(reg))
	root.AddCommand(newRunCmd(reg))

	return root, reg, nil
}

// MustRoot panics on catalog load failure (used by main).
func MustRoot() *cobra.Command {
	root, _, err := NewRoot()
	if err != nil {
		panic(fmt.Sprintf("at init: %v", err))
	}
	return root
}

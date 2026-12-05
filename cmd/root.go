package cmd

import (
	"fmt"

	"github.com/praneethravuri/vulcan/internal/catalog"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools"
	"github.com/spf13/cobra"
)

// Version is set via -ldflags during build.
var Version = "0.1.0"

// NewRoot builds the vu command tree.
func NewRoot() (*cobra.Command, *registry.Registry, error) {
	file, err := catalog.Load()
	if err != nil {
		return nil, nil, err
	}
	reg := registry.New(file)
	tools.RegisterAll(reg)

	root := &cobra.Command{
		Use:   "vu",
		Short: "Local utility tools for agents, humans, and harnesses",
		Long: `vu exposes a catalog of local utility tools as a CLI.

Tool ids are stable kebab-case slugs (e.g. json-formatter). The registry lists
all catalogued tools; unimplemented ones return a structured stub error.`,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.PersistentFlags().Bool("json", false, "emit vu.v1 JSON envelopes")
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
		panic(fmt.Sprintf("vu init: %v", err))
	}
	return root
}

package cmd

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/output"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func newRunCmd(reg *registry.Registry) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run <tool-id> [args...]",
		Short: "Run a tool by catalog slug",
		Args:  cobra.MinimumNArgs(1),
		RunE: respond(func(cmd *cobra.Command, args []string) (any, error) {
			tool, ok := reg.Get(args[0])
			if !ok {
				return nil, notFound(args[0])
			}
			return runTool(cmd, tool, args[1:])
		}),
	}
	for _, tool := range reg.Tools() {
		child := &cobra.Command{
			Use:   tool.ID + " [args...]",
			Short: tool.Name,
			Long:  tool.Description,
			RunE: respond(func(cmd *cobra.Command, args []string) (any, error) {
				return runTool(cmd, tool, args)
			}),
		}
		for _, option := range tool.Options {
			bindOption(child.Flags(), option)
			bindParentBoolHint(cmd, option)
		}
		cmd.AddCommand(child)
	}
	cmd.InitDefaultHelpFlag()
	return cmd
}

func runTool(cmd *cobra.Command, tool *registry.Tool, args []string) (any, error) {
	if tool.Status == registry.StatusUnavailable {
		details := output.UnavailableError(tool.ID, tool.Unavailable)
		return nil, &commandError{cause: fmt.Errorf("unavailable: %s", details.Message), details: details}
	}
	if tool.Status == registry.StatusStub || tool.Run == nil {
		return nil, &commandError{
			cause:   fmt.Errorf("stub: %s is not implemented yet", tool.ID),
			details: output.StubError(tool.ID),
		}
	}

	flags := make(map[string]string, len(tool.Options))
	for _, option := range tool.Options {
		if flag := cmd.Flags().Lookup(option.Name); flag != nil && flag.Changed {
			flags[option.Name] = flag.Value.String()
		}
	}

	in := registry.Input{Args: args, Flags: flags, Stdin: commandStdin(cmd)}
	out, err := tool.Run(cmd.Context(), in)
	if !jsonEnabled(cmd) && out.Stdout != "" {
		fmt.Fprint(cmd.OutOrStdout(), out.Stdout)
		if !strings.HasSuffix(out.Stdout, "\n") {
			fmt.Fprintln(cmd.OutOrStdout())
		}
	}
	data := map[string]any{
		"tool":         tool.ID,
		"stdout":       out.Stdout,
		"content_type": out.ContentType,
		"meta":         out.Meta,
	}
	if err != nil {
		var partial any
		if out.Stdout != "" || out.Meta != nil {
			partial = data
		}
		return nil, &commandError{cause: err, data: partial, details: output.Error{
			Code: "run_failed", Message: err.Error(), Tool: tool.ID, Status: string(tool.Status),
		}}
	}
	return data, nil
}

func commandStdin(cmd *cobra.Command) io.Reader {
	in := cmd.InOrStdin()
	if in == os.Stdin {
		if fi, err := os.Stdin.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
			return strings.NewReader("")
		}
	}
	return in
}

// Cobra searches the parent flags for valueless options before the
// tool ID. Local hints do not enter the child's flag set.
func bindParentBoolHint(parent *cobra.Command, option registry.Option) {
	if option.Type != "bool" || option.RequireValue || parent.Flags().Lookup(option.Name) != nil {
		return
	}
	bindOption(parent.Flags(), option)
	_ = parent.Flags().MarkHidden(option.Name)
}

func bindOption(flags *pflag.FlagSet, option registry.Option) {
	if option.Decimal {
		value := decimalValue{kind: option.Type, bits: strconv.IntSize}
		if option.Type == "int64" {
			value.bits = 64
			value.number, _ = option.Default.(int64)
		} else if n, ok := option.Default.(int); ok {
			value.number = int64(n)
		}
		flags.Var(&value, option.Name, option.Help)
		return
	}
	switch option.Type {
	case "string":
		value, _ := option.Default.(string)
		flags.String(option.Name, value, option.Help)
	case "bool":
		value, _ := option.Default.(bool)
		flags.Bool(option.Name, value, option.Help)
		if option.RequireValue {
			flags.Lookup(option.Name).NoOptDefVal = ""
		}
	case "int":
		value, _ := option.Default.(int)
		flags.Int(option.Name, value, option.Help)
	case "int64":
		value, _ := option.Default.(int64)
		flags.Int64(option.Name, value, option.Help)
	case "float64":
		value, _ := option.Default.(float64)
		flags.Float64(option.Name, value, option.Help)
	default:
		panic(fmt.Sprintf("unknown type %q for option --%s", option.Type, option.Name))
	}
}

type decimalValue struct {
	kind   string
	bits   int
	number int64
}

func (v *decimalValue) String() string { return strconv.FormatInt(v.number, 10) }
func (v *decimalValue) Type() string   { return v.kind }

func (v *decimalValue) Set(raw string) error {
	number, err := strconv.ParseInt(raw, 10, v.bits)
	if err != nil {
		return err
	}
	v.number = number
	return nil
}

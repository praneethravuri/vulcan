package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/praneethravuri/vulcan/internal/output"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var errStub = fmt.Errorf("stub")
var errUnavailable = fmt.Errorf("unavailable")

func newRunCmd(reg *registry.Registry) *cobra.Command {
	cmd := &cobra.Command{
		Use:                "run <tool-id> [args...]",
		Short:              "Run a tool by catalog slug",
		Args:               cobra.MinimumNArgs(1),
		DisableFlagParsing: false,
		RunE: func(cmd *cobra.Command, args []string) error {
			id := args[0]
			toolArgs := args[1:]
			t, ok := reg.Get(id)
			if !ok {
				jsonOut, _ := cmd.Root().PersistentFlags().GetBool("json")
				if jsonOut {
					_ = output.WriteErr(cmd.OutOrStdout(), output.Error{
						Code:    "not_found",
						Message: fmt.Sprintf("unknown tool id %q", id),
						Tool:    id,
					})
					return fmt.Errorf("unknown tool id %q", id)
				}
				return fmt.Errorf("unknown tool id %q", id)
			}

			jsonOut, _ := cmd.Root().PersistentFlags().GetBool("json")
			if t.Status == registry.StatusUnavailable {
				msg := t.Unavailable
				if msg == "" {
					msg = "tool is unavailable in this build"
				}
				if jsonOut {
					_ = output.WriteErr(cmd.OutOrStdout(), output.UnavailableError(id, msg))
					cmd.SilenceErrors = true
					return errUnavailable
				}
				return fmt.Errorf("unavailable: %s", msg)
			}
			if t.Status == registry.StatusStub || t.Run == nil {
				if jsonOut {
					_ = output.WriteErr(cmd.OutOrStdout(), output.StubError(id))
					cmd.SilenceErrors = true
					return errStub
				}
				return fmt.Errorf("stub: %s is not implemented yet", id)
			}

			flags := collectToolFlags(cmd)
			in := registry.Input{
				Args:  toolArgs,
				Flags: flags,
				Stdin: cmd.InOrStdin(),
			}
			if fi, err := os.Stdin.Stat(); err == nil && (fi.Mode()&os.ModeCharDevice) != 0 {
				in.Stdin = strings.NewReader("")
			}

			out, err := t.Run(cmd.Context(), in)
			if err != nil {
				if jsonOut {
					fail := output.Error{
						Code:    "run_failed",
						Message: err.Error(),
						Tool:    id,
						Status:  string(t.Status),
					}
					if out.Stdout != "" || out.Meta != nil {
						_ = output.WriteFail(cmd.OutOrStdout(), fail, map[string]any{
							"tool":         id,
							"stdout":       out.Stdout,
							"content_type": out.ContentType,
							"meta":         out.Meta,
						})
					} else {
						_ = output.WriteErr(cmd.OutOrStdout(), fail)
					}
				} else if out.Stdout != "" {
					fmt.Fprint(cmd.OutOrStdout(), out.Stdout)
					if !strings.HasSuffix(out.Stdout, "\n") {
						fmt.Fprintln(cmd.OutOrStdout())
					}
				}
				return err
			}

			if jsonOut {
				return output.WriteOK(cmd.OutOrStdout(), map[string]any{
					"tool":         id,
					"stdout":       out.Stdout,
					"content_type": out.ContentType,
					"meta":         out.Meta,
				})
			}
			fmt.Fprint(cmd.OutOrStdout(), out.Stdout)
			if out.Stdout != "" && !strings.HasSuffix(out.Stdout, "\n") {
				fmt.Fprintln(cmd.OutOrStdout())
			}
			return nil
		},
	}

	cmd.Flags().String("indent", "2", "json indent spaces")
	cmd.Flags().Bool("minify", false, "minify instead of beautify")
	cmd.Flags().String("to", "json", "conversion target (json|yaml)")
	cmd.Flags().String("algo", "sha256", "hash algorithm")
	cmd.Flags().String("case", "snake", "target case for case-converter")
	cmd.Flags().Int("count", 5, "lorem paragraph count or uuid/passphrase count")
	cmd.Flags().Int("words", 4, "passphrase word count (alias of --count)")
	cmd.Flags().Int("length", 16, "password / random / pin length")
	cmd.Flags().String("charset", "alnum", "password charset: alnum|alpha|hex|ascii")
	cmd.Flags().String("find", "", "find-replace search string")
	cmd.Flags().String("replace", "", "find-replace replacement")
	cmd.Flags().String("unit", "auto", "bytes-converter unit")
	cmd.Flags().Int("version", 4, "uuid version (only 4)")
	cmd.Flags().String("key", "", "hmac key for hash-generator")
	cmd.Flags().String("in", "", "input file path (image/pdf/zip bytes)")
	cmd.Flags().String("out", "", "output file or directory path")
	cmd.Flags().Int("width", 0, "target width in pixels")
	cmd.Flags().Int("height", 0, "target height in pixels")
	cmd.Flags().Float64("percent", 0, "scale percent for image-resize")
	cmd.Flags().Int("angle", 90, "rotation angle (90|180|270)")
	cmd.Flags().String("direction", "h", "flip direction (h|v|horizontal|vertical)")
	cmd.Flags().String("x", "", "offset or crop origin x")
	cmd.Flags().String("y", "", "offset or crop origin y")
	cmd.Flags().String("format", "", "output image format (png|jpeg|gif)")
	cmd.Flags().Int("quality", 75, "jpeg quality 1-100")
	cmd.Flags().Int("span", 1, "pdf-split pages per output file")
	cmd.Flags().Float64("freq", 440, "tone frequency in Hz")
	cmd.Flags().Float64("seconds", 1, "duration in seconds")
	cmd.Flags().Int("rate", 44100, "audio sample rate")
	cmd.Flags().Int("delay", 100, "gif frame delay in milliseconds")
	cmd.Flags().String("mode", "", "tool mode (encode|decode, of|is|change, …)")
	cmd.Flags().String("pattern", "", "regex pattern for regex-tester")
	cmd.Flags().String("from", "", "source unit (temperature C|F|K)")
	cmd.Flags().String("a", "", "first operand for percentage-calculator")
	cmd.Flags().String("b", "", "second operand for percentage-calculator")
	cmd.Flags().String("renderer", "", "pdf-render renderer (pdftoppm)")
	cmd.Flags().String("dpi", "", "pdf-render resolution in DPI")
	cmd.Flags().String("factor", "", "speed/scale factor")
	cmd.Flags().String("gamma", "", "gamma exponent")
	cmd.Flags().String("padding", "", "border padding in pixels")
	cmd.Flags().String("size", "", "block or tile size")
	cmd.Flags().String("cols", "", "column count")
	cmd.Flags().String("levels", "", "posterize levels")
	cmd.Flags().String("threshold", "", "threshold value")

	for _, name := range []string{
		"apply",
		"base",
		"bg",
		"bits",
		"blur",
		"body",
		"bom",
		"bpm",
		"break",
		"bump",
		"c",
		"color",
		"column",
		"columns",
		"contains",
		"d",
		"date",
		"days",
		"dice",
		"digits",
		"dob",
		"email",
		"encryption",
		"expr",
		"fg",
		"gain",
		"gutter",
		"header",
		"hours",
		"inches",
		"invalid",
		"kind",
		"limit",
		"max",
		"message",
		"method",
		"min",
		"n",
		"name",
		"newline",
		"op",
		"order",
		"p",
		"pages",
		"passphrase",
		"password",
		"path",
		"period",
		"phone",
		"preferred",
		"prefix",
		"px",
		"quote",
		"radius",
		"ratio",
		"rows",
		"campaign",
		"content",
		"medium",
		"scope",
		"secret",
		"seed",
		"sep",
		"sex",
		"solve",
		"source",
		"ssid",
		"stack",
		"start",
		"steps",
		"style",
		"sub",
		"table",
		"term",
		"text",
		"time",
		"type",
		"ua",
		"url",
		"utm_campaign",
		"utm_content",
		"utm_medium",
		"utm_source",
		"utm_term",
		"values",
		"weights",
		"which",
		"work",
		"wpm",
		"zones",
	} {
		cmd.Flags().String(name, "", name)
	}

	return cmd
}

func collectToolFlags(cmd *cobra.Command) map[string]string {
	out := map[string]string{}
	cmd.Flags().Visit(func(f *pflag.Flag) {
		out[f.Name] = f.Value.String()
	})
	return out
}

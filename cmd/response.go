package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"

	"charm.land/fang/v2"
	"github.com/praneethravuri/vulcan/internal/output"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type commandError struct {
	cause   error
	details output.Error
	data    any
}

func (e *commandError) Error() string { return e.cause.Error() }
func (e *commandError) Unwrap() error { return e.cause }

type flagParseError struct{ error }

func (e *flagParseError) Unwrap() error { return e.error }

func jsonEnabled(cmd *cobra.Command) bool {
	value, _ := cmd.Root().PersistentFlags().GetBool("json")
	return value
}

func respond(fn func(*cobra.Command, []string) (any, error)) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		data, err := fn(cmd, args)
		if err != nil || !jsonEnabled(cmd) {
			return err
		}
		return output.WriteOK(cmd.OutOrStdout(), data)
	}
}

func notFound(id string) *commandError {
	err := fmt.Errorf("unknown tool id %q", id)
	return &commandError{cause: err, details: output.Error{
		Code: "not_found", Message: err.Error(), Tool: id,
	}}
}

func Execute(ctx context.Context, root *cobra.Command, args []string) error {
	root.SetArgs(append([]string{}, args...))
	return fang.Execute(ctx, root,
		fang.WithVersion(Version),
		fang.WithNotifySignal(os.Interrupt),
		fang.WithErrorHandler(func(w io.Writer, styles fang.Styles, err error) {
			jsonOut := jsonEnabled(root)
			failure, toolError := errors.AsType[*commandError](err)
			if !toolError {
				target, remaining, findErr := root.Find(args)
				if _, flagError := errors.AsType[*flagParseError](err); flagError || findErr != nil {
					jsonOut = jsonAfterFlagError(target, remaining, jsonOut)
				}
			}
			if !jsonOut {
				fang.DefaultErrorHandler(w, styles, err)
				return
			}
			details := output.Error{Code: "usage", Message: err.Error()}
			var data any
			if toolError {
				details, data = failure.details, failure.data
			}
			_ = output.WriteFail(root.OutOrStdout(), details, data)
		}),
	)
}

func jsonAfterFlagError(target *cobra.Command, args []string, jsonOut bool) bool {
	flags := pflag.NewFlagSet(target.Name(), pflag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.ParseErrorsAllowlist.UnknownFlags = true
	target.Flags().VisitAll(func(f *pflag.Flag) {
		flag := *f
		flags.AddFlag(&flag)
	})
	// Read the mode even when an earlier option failed validation. Using the
	// selected command's flags preserves value consumption and the -- separator.
	readJSONFlag := func(f *pflag.Flag, value string) error {
		if f.Name == "json" {
			if enabled, err := strconv.ParseBool(value); err == nil {
				jsonOut = enabled
			}
		}
		return nil
	}
	args = slices.Clone(args)
	for {
		err := flags.ParseAll(args, readJSONFlag)
		syntax, ok := errors.AsType[*pflag.InvalidSyntaxError](err)
		if !ok {
			break
		}
		for i, arg := range args {
			if arg == syntax.GetSpecifiedFlag() {
				args[i] = "-"
			}
		}
	}
	return jsonOut
}

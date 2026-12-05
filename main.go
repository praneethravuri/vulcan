package main

import (
	"context"
	"io"
	"os"
	"strconv"
	"strings"

	"charm.land/fang/v2"
	"github.com/praneethravuri/vulcan/cmd"
	"github.com/praneethravuri/vulcan/internal/output"
)

func main() {
	root := cmd.MustRoot()
	opts := []fang.Option{
		fang.WithVersion(cmd.Version),
		fang.WithNotifySignal(os.Interrupt),
	}
	if wantJSON(os.Args) {
		opts = append(opts, fang.WithErrorHandler(jsonErrorHandler))
	}
	if err := fang.Execute(context.Background(), root, opts...); err != nil {
		os.Exit(1)
	}
}

func wantJSON(args []string) bool {
	for _, a := range args {
		switch {
		case a == "--json":
			return true
		case strings.HasPrefix(a, "--json="):
			v, err := strconv.ParseBool(strings.TrimPrefix(a, "--json="))
			if err == nil && v {
				return true
			}
		}
	}
	return false
}

func jsonErrorHandler(w io.Writer, styles fang.Styles, err error) {
	if err == nil {
		return
	}
	if isCobraUsage(err) {
		_ = output.WriteErr(os.Stdout, output.Error{
			Code:    "usage",
			Message: err.Error(),
		})
		return
	}
}

func isCobraUsage(err error) bool {
	s := strings.ToLower(err.Error())
	if strings.Contains(s, "requires at least") && strings.Contains(s, "arg") && strings.Contains(s, "received") {
		return true
	}
	needles := []string{
		"flag needs an argument:",
		"unknown flag:",
		"unknown shorthand flag:",
		"unknown command",
		"invalid argument",
		"accepts ",
		"required flag",
	}
	for _, p := range needles {
		if strings.Contains(s, p) {
			return true
		}
	}
	return false
}

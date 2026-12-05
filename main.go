package main

import (
	"context"
	"os"

	"charm.land/fang/v2"
	"github.com/praneethravuri/agent-tools/cmd"
)

func main() {
	root := cmd.MustRoot()
	if err := fang.Execute(
		context.Background(),
		root,
		fang.WithVersion(cmd.Version),
		fang.WithNotifySignal(os.Interrupt),
	); err != nil {
		os.Exit(1)
	}
}

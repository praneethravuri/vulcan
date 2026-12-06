package main

import (
	"context"
	"os"

	"github.com/praneethravuri/vulcan/cmd"
)

func main() {
	if err := cmd.Execute(context.Background(), cmd.MustRoot(), os.Args[1:]); err != nil {
		os.Exit(1)
	}
}

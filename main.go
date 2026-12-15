package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/wkqco33/go-updater/cmd"
)

func main() {
	// Cancel in-flight work on Ctrl-C/SIGTERM so temporary directories are
	// removed and the process exits with 130 instead of dying mid-cleanup.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := cmd.ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if hint := cmd.RuntimeHint(err); hint != "" {
			fmt.Fprintln(os.Stderr, hint)
		}
		os.Exit(cmd.ExitCode(err))
	}
}

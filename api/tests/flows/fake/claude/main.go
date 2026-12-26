package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/host"
)

func main() {
	os.Exit(execute())
}

func execute() int {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT)
	defer stop()
	return Run(ctx, host.ProcessEnvironment())
}

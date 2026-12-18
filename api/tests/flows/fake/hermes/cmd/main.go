package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/cmd/internal/environment"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/cmd/internal/serve"
)

func main() {
	os.Exit(execute())
}

func execute() int {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT)
	defer stop()
	return serve.Run(ctx, environment.Environment{Args: os.Args[1:], Lookup: os.LookupEnv, Stdout: os.Stdout, Exit: os.Exit, Executable: executable(), Parent: os.Getppid()})
}

func executable() string {
	path, err := os.Executable()
	if err != nil {
		return os.Args[0]
	}
	return path
}

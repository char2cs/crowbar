package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	self, err := os.Executable()
	if err != nil {
		stop()
		os.Exit(exitNoGit)
	}
	code := Run(Environment{
		Args:   os.Args[1:],
		Stdout: os.Stdout,
		Done:   ctx.Done(),
		Real:   realGit(ctx, self, os.Getenv("PATH")),
	})
	stop()
	os.Exit(code)
}

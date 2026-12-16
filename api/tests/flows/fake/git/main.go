package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	code := Run(Environment{Args: os.Args[1:], Stdout: os.Stdout, Done: ctx.Done()})
	stop()
	os.Exit(code)
}

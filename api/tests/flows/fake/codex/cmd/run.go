package main

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

const (
	exitClean   = 0
	exitFailure = 2
	verbServe   = "app-server"
	verbResume  = "resume"
	idPrefix    = "fake"
)

func Run(
	ctx context.Context,
	env Environment,
) int {
	if len(env.Args) > 0 && env.Args[0] == verbResume {
		<-ctx.Done()
		return exitClean
	}
	if len(env.Args) == 0 || env.Args[0] != verbServe {
		return exitFailure
	}
	selected, err := script.FromEnv(env.Lookup)
	if err != nil {
		return exitFailure
	}
	server, err := codex.New(selected, codex.SystemPacer, codex.Sequence(idPrefix), codex.NewMemorySessions())
	if err != nil {
		return exitFailure
	}
	if err = server.Serve(ctx, env.Stdin, env.Stdout); err != nil && ctx.Err() == nil {
		return exitFailure
	}
	return exitClean
}

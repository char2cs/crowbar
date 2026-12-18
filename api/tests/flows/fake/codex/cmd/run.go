package main

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

const (
	exitClean    = 0
	exitFailure  = 2
	verbServe    = "app-server"
	verbResume   = "resume"
	idPrefix     = "fake"
	sessionsName = "codex-sessions"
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
	path, found := env.Lookup(script.EnvScript)
	if !found {
		return exitFailure
	}
	sessions := port.NewFileSessions(filepath.Join(filepath.Dir(path), sessionsName))
	server, err := codex.New(selected, port.SystemPacer, port.Sequence(fmt.Sprintf("%s-%d", idPrefix, env.PID)), sessions)
	if err != nil {
		return exitFailure
	}
	if err = server.Serve(ctx, env.Stdin, env.Stdout); err != nil && ctx.Err() == nil {
		return exitFailure
	}
	return exitClean
}

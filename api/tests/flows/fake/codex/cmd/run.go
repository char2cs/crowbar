package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/fake"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"
	"github.com/char2cs/crowbar/api/tests/flows/fake/mcp"
)

const (
	exitClean    = 0
	exitFailure  = 2
	verbServe    = "app-server"
	verbResume   = "resume"
	idPrefix     = "fake"
	sessionsName = "codex-sessions"
	flagPrefix   = "-"
)

func verbOf(args []string) string {
	at := slices.IndexFunc(args, func(arg string) bool {
		return !strings.HasPrefix(arg, flagPrefix)
	})
	if at < 0 {
		return ""
	}
	return args[at]
}

func Run(
	ctx context.Context,
	env Environment,
) int {
	verb := verbOf(env.Args)
	if verb == verbResume {
		<-ctx.Done()
		return exitClean
	}
	if verb != verbServe {
		return exitFailure
	}
	selected, err := fake.FromEnv(env.Lookup)
	if err != nil {
		return exitFailure
	}
	path, found := env.Lookup(fake.EnvScript)
	if !found {
		return exitFailure
	}
	sessions := port.NewFileSessions(filepath.Join(filepath.Dir(path), sessionsName))
	tools := mcp.NewMCPClient(toolServers(env.Args, env.Lookup))
	defer closeTools(tools)
	server, err := codex.New(selected, port.SystemPacer, port.Sequence(fmt.Sprintf("%s-%d", idPrefix, env.PID)), sessions, tools)
	if err != nil {
		return exitFailure
	}
	if err = server.Serve(ctx, env.Stdin, env.Stdout); err != nil && ctx.Err() == nil {
		return exitFailure
	}
	return exitClean
}

func closeTools(
	tools io.Closer,
) {
	if err := tools.Close(); err != nil {
		slog.Warn("fake codex: close the tool servers", "err", err)
	}
}

package fork_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"syscall"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun/fork"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
)

const notFound = "Crowbar couldn’t find the codex command on this machine. Install it and make sure it’s on your PATH, then try again."

func forkRequest(
	prompt string,
) flow.ForkRequest {
	return flow.ForkRequest{
		RunnerID: "r1", ProviderID: "codex", ThreadID: "t1", SpaceID: "sp", Argv: []string{"codex"},
		PromptMessage: prompt, ArgvSelection: selection.Selection{Model: "argv"}, APISelection: selection.Selection{Model: "api"},
	}
}

func TestSpawnForkRunForksTheCLI(t *testing.T) {
	h := fork.NewSpawnHarness(t)
	sessionID, carried, err := h.Fork.Run(context.Background(), forkRequest(""), nil)
	require.NoError(t, err)
	require.Equal(t, "term-1", sessionID)
	require.Equal(t, "argv", carried.Model)
	require.Equal(t, []domainterminal.Owner{{SpaceID: "sp", ThreadID: "t1"}}, h.Terminal.Owners, "the thread lists its agent's terminal")
}

func TestSpawnForkRunExplainsWhyTheCommandDidNotStart(t *testing.T) {
	const program = "/opt/bin/codex"
	tests := []struct {
		name  string
		cause error
		want  problem.Problem
	}{
		{
			name:  "not on the path",
			cause: terminal.ErrCommandNotFound,
			want:  problem.Problem{Code: problem.FailedDependency, Message: notFound},
		},
		{
			name:  "the program file is missing",
			cause: fmt.Errorf("tty: pty start: %w", &fs.PathError{Op: "fork/exec", Path: program, Err: syscall.ENOENT}),
			want:  problem.Problem{Code: problem.FailedDependency, Message: notFound},
		},
		{
			name:  "the program is not executable",
			cause: fmt.Errorf("tty: pty start: %w", &fs.PathError{Op: "fork/exec", Path: program, Err: syscall.EACCES}),
			want: problem.Problem{
				Code:    problem.AgentNotStarted,
				Message: "Crowbar isn’t allowed to run the codex command. Check the program’s permissions: " + program,
			},
		},
		{
			name:  "anything else",
			cause: errors.New("tty: pty start: out of ptys"),
			want: problem.Problem{
				Code:    problem.AgentNotStarted,
				Message: "Crowbar couldn’t start codex. The log has the details.",
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := fork.NewSpawnHarness(t)
			h.Terminal.CreateErr = tc.cause
			request := forkRequest("")
			request.Argv = []string{program}

			_, _, err := h.Fork.Run(context.Background(), request, nil)

			require.Error(t, err)
			require.Equal(t, tc.want, problem.Of(err))
			require.ErrorContains(t, err, tc.cause.Error())
			require.NotEmpty(t, h.Dirs.Reaped)
		})
	}
}

func TestSpawnForkRunAdoptsAnExistingConnection(t *testing.T) {
	h := fork.NewSpawnHarness(t)
	h.Conns.Set("r1", fork.NewConn(t))
	sessionID, carried, err := h.Fork.Run(context.Background(), forkRequest(""), nil)
	require.NoError(t, err)
	require.Empty(t, sessionID)
	require.Equal(t, "api", carried.Model)
	require.Empty(t, h.Terminal.Created)
}

func TestSpawnForkRunCarriesThePromptOverTheConnection(t *testing.T) {
	h := fork.NewSpawnHarness(t)
	h.Conns.Set("r1", fork.NewFailingConn(t))
	_, _, err := h.Fork.Run(context.Background(), forkRequest("hello"), nil)
	require.ErrorIs(t, err, supplier.ErrPromptUndeliverable)
}

func TestSpawnForkRunAttachedCLICarriesThePrompt(t *testing.T) {
	h := fork.NewSpawnHarness(t)
	_, _, err := h.Fork.Run(context.Background(), forkRequest("hello"), []string{"attach"})
	require.ErrorIs(t, err, supplier.ErrPromptUndeliverable)
	require.Contains(t, h.Terminal.Terminate, "term-1")
}

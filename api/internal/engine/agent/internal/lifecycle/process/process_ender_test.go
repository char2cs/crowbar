package process_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/connfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/processfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func newEnder(
	term *processfix.FakeTerminal,
	live live.RunnerLive,
	exits *processfix.FakeExits,
) enderRoles {
	ending, displacing, closing := process.NewEnder(term, binding.NewAttached[*spawn.AliasDescriptor](), connfix.NewConns(), live, exits)
	return enderRoles{Ending: ending, Displacing: displacing, Closing: closing}
}

type enderRoles struct {
	process.Ending
	process.Displacing
	process.Closing
}

func TestProcessEnderEndProcesses(t *testing.T) {
	tests := []struct {
		name     string
		Terminal string
		Err      error
		wantPty  bool
		wantErr  bool
		wantCall []string
	}{
		{name: "terminates its terminal", Terminal: "s1", wantPty: true, wantCall: []string{"s1"}},
		{name: "terminal already gone", Terminal: "s1", Err: port.ErrTerminalSessionNotFound, wantCall: []string{"s1"}},
		{name: "terminate fails", Terminal: "s1", Err: errors.New("x"), wantErr: true, wantCall: []string{"s1"}},
		{name: "no terminal"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			term := &processfix.FakeTerminal{Err: tc.Err}
			ender := newEnder(term, table.NewTable[runlive.RunnerExit](), &processfix.FakeExits{})
			pty, err := ender.EndProcesses(context.Background(), model.Runner{ID: "r1", TerminalSession: tc.Terminal})
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, tc.wantPty, pty)
			require.Equal(t, tc.wantCall, term.Terminate)
		})
	}
}

func TestProcessEnderQuitWaitsForTerminalExit(t *testing.T) {
	live := table.NewTable[runlive.RunnerExit]()
	runner := model.Runner{ID: "r1", CurrentChatID: "t1", TerminalSession: "s1"}
	require.NoError(t, live.Add(runner))
	term := &processfix.FakeTerminal{OnExit: func(string) { live.Remove("r1") }}
	exits := &processfix.FakeExits{}
	require.NoError(t, newEnder(term, live, exits).Quit(context.Background(), runner, model.AgentExitDisplaced))
	require.Equal(t, []string{"s1"}, term.Terminate)
	require.Empty(t, exits.Unheld)
}

func TestProcessEnderQuitWithoutTerminalEndsUnheld(t *testing.T) {
	live := table.NewTable[runlive.RunnerExit]()
	runner := model.Runner{ID: "r1", CurrentChatID: "t1"}
	require.NoError(t, live.Add(runner))
	exits := &processfix.FakeExits{OnUnheld: func(id string) { live.Remove(id) }}
	require.NoError(t, newEnder(&processfix.FakeTerminal{}, live, exits).Quit(context.Background(), runner, model.AgentExitDisplaced))
	require.Equal(t, []string{"r1"}, exits.Unheld)
}

func TestProcessEnderRetireKeepsRunnerLiveWhenTerminateFails(t *testing.T) {
	live := table.NewTable[runlive.RunnerExit]()
	runner := model.Runner{ID: "r1", CurrentChatID: "t1", TerminalSession: "s1"}
	require.NoError(t, live.Add(runner))
	ender := newEnder(&processfix.FakeTerminal{Err: errors.New("x")}, live, &processfix.FakeExits{})
	_, err := ender.Retire(context.Background(), runner, model.AgentExitDisplaced)
	require.Error(t, err)
	view, ok := live.View("t1")
	require.True(t, ok)
	require.False(t, view.Exiting)
}

func TestProcessEnderRetireOfUnknownRunner(t *testing.T) {
	ender := newEnder(&processfix.FakeTerminal{}, table.NewTable[runlive.RunnerExit](), &processfix.FakeExits{})
	exited, err := ender.Retire(context.Background(), model.Runner{ID: "gone", CurrentChatID: "t1"}, "x")
	require.NoError(t, err)
	require.Nil(t, exited)
}

func TestProcessEnderQuitOutgoingCLI(t *testing.T) {
	live := table.NewTable[runlive.RunnerExit]()
	require.NoError(t, live.Add(model.Runner{ID: "r1", CurrentChatID: "t1", TerminalSession: "s1"}))
	term := &processfix.FakeTerminal{OnExit: func(string) { live.Remove("r1") }}
	ender := newEnder(term, live, &processfix.FakeExits{})
	require.NoError(t, ender.QuitOutgoingCLI(context.Background(), "t1"))
	require.NoError(t, ender.QuitOutgoingCLI(context.Background(), "t1"))
	require.Equal(t, []string{"s1"}, term.Terminate)
}

func TestProcessEnderMarkOutgoingEnding(t *testing.T) {
	live := table.NewTable[runlive.RunnerExit]()
	require.NoError(t, live.Add(model.Runner{ID: "r1", CurrentChatID: "t1"}))
	newEnder(&processfix.FakeTerminal{}, live, &processfix.FakeExits{}).MarkOutgoingEnding("t1")
	view, ok := live.View("t1")
	require.True(t, ok)
	require.True(t, view.Exiting)
}

func TestProcessEnderClaimEnd(t *testing.T) {
	live := table.NewTable[runlive.RunnerExit]()
	require.NoError(t, live.Add(model.Runner{ID: "r1", CurrentChatID: "t1"}))
	ender := newEnder(&processfix.FakeTerminal{}, live, &processfix.FakeExits{})
	claim, ok := ender.ClaimEnd("r1")
	require.True(t, ok)
	require.Equal(t, "r1", claim.Runner.ID)
	_, again := ender.ClaimEnd("r1")
	require.False(t, again)
	_, missing := ender.ClaimEnd("nope")
	require.False(t, missing)
}

package lifecycle_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/attached"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

type fakeTerminal struct {
	mu        sync.Mutex
	terminate []string
	err       error
	onExit    func(sessionID string)
	created   []string
	createErr error
}

func (f *fakeTerminal) CreateCommand(
	_ context.Context,
	spaceID string,
	_ string,
	argv []string,
	_ []string,
	_ func(int, string),
) (
	string,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.created = append(f.created, fmt.Sprint(spaceID, argv))
	return "term-1", f.createErr
}

func (f *fakeTerminal) TerminateGraceful(
	_ context.Context,
	sessionID string,
) error {
	f.mu.Lock()
	f.terminate = append(f.terminate, sessionID)
	err, onExit := f.err, f.onExit
	f.mu.Unlock()
	if err == nil && onExit != nil {
		onExit(sessionID)
	}
	return err
}

func (f *fakeTerminal) Write(
	_ context.Context,
	_ string,
	_ []byte,
) error {
	return nil
}

func newEnder(
	term *fakeTerminal,
	live *lifecycle.RunnerLive,
	exits *fakeExits,
) *lifecycle.ProcessEnder {
	return lifecycle.NewProcessEnder(term, attached.NewAttached[*spawn.AliasDescriptor](), newConns(), live, exits)
}

func TestProcessEnderEndProcesses(t *testing.T) {
	tests := []struct {
		name     string
		terminal string
		err      error
		wantPty  bool
		wantErr  bool
		wantCall []string
	}{
		{name: "terminates its terminal", terminal: "s1", wantPty: true, wantCall: []string{"s1"}},
		{name: "terminal already gone", terminal: "s1", err: port.ErrTerminalSessionNotFound, wantCall: []string{"s1"}},
		{name: "terminate fails", terminal: "s1", err: errors.New("x"), wantErr: true, wantCall: []string{"s1"}},
		{name: "no terminal"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			term := &fakeTerminal{err: tc.err}
			ender := newEnder(term, table.NewTable[lifecycle.RunnerExit](), &fakeExits{})
			pty, err := ender.EndProcesses(context.Background(), session.Runner{ID: "r1", TerminalSession: tc.terminal})
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, tc.wantPty, pty)
			require.Equal(t, tc.wantCall, term.terminate)
		})
	}
}

func TestProcessEnderQuitWaitsForTerminalExit(t *testing.T) {
	live := table.NewTable[lifecycle.RunnerExit]()
	runner := session.Runner{ID: "r1", CurrentChatID: "t1", TerminalSession: "s1"}
	require.NoError(t, live.Add(runner))
	term := &fakeTerminal{onExit: func(string) { live.Remove("r1") }}
	exits := &fakeExits{}
	require.NoError(t, newEnder(term, live, exits).Quit(context.Background(), runner, exit.Displaced))
	require.Equal(t, []string{"s1"}, term.terminate)
	require.Empty(t, exits.unheld)
}

func TestProcessEnderQuitWithoutTerminalEndsUnheld(t *testing.T) {
	live := table.NewTable[lifecycle.RunnerExit]()
	runner := session.Runner{ID: "r1", CurrentChatID: "t1"}
	require.NoError(t, live.Add(runner))
	exits := &fakeExits{onUnheld: func(id string) { live.Remove(id) }}
	require.NoError(t, newEnder(&fakeTerminal{}, live, exits).Quit(context.Background(), runner, exit.Displaced))
	require.Equal(t, []string{"r1"}, exits.unheld)
}

func TestProcessEnderRetireKeepsRunnerLiveWhenTerminateFails(t *testing.T) {
	live := table.NewTable[lifecycle.RunnerExit]()
	runner := session.Runner{ID: "r1", CurrentChatID: "t1", TerminalSession: "s1"}
	require.NoError(t, live.Add(runner))
	ender := newEnder(&fakeTerminal{err: errors.New("x")}, live, &fakeExits{})
	_, err := ender.Retire(context.Background(), runner, exit.Displaced)
	require.Error(t, err)
	view, ok := live.View("t1")
	require.True(t, ok)
	require.False(t, view.Exiting)
}

func TestProcessEnderRetireOfUnknownRunner(t *testing.T) {
	ender := newEnder(&fakeTerminal{}, table.NewTable[lifecycle.RunnerExit](), &fakeExits{})
	exited, err := ender.Retire(context.Background(), session.Runner{ID: "gone", CurrentChatID: "t1"}, "x")
	require.NoError(t, err)
	require.Nil(t, exited)
}

func TestProcessEnderQuitOutgoingCLI(t *testing.T) {
	live := table.NewTable[lifecycle.RunnerExit]()
	require.NoError(t, live.Add(session.Runner{ID: "r1", CurrentChatID: "t1", TerminalSession: "s1"}))
	term := &fakeTerminal{onExit: func(string) { live.Remove("r1") }}
	ender := newEnder(term, live, &fakeExits{})
	require.NoError(t, ender.QuitOutgoingCLI(context.Background(), "t1"))
	require.NoError(t, ender.QuitOutgoingCLI(context.Background(), "t1"))
	require.Equal(t, []string{"s1"}, term.terminate)
}

func TestProcessEnderMarkOutgoingEnding(t *testing.T) {
	live := table.NewTable[lifecycle.RunnerExit]()
	require.NoError(t, live.Add(session.Runner{ID: "r1", CurrentChatID: "t1"}))
	newEnder(&fakeTerminal{}, live, &fakeExits{}).MarkOutgoingEnding("t1")
	view, ok := live.View("t1")
	require.True(t, ok)
	require.True(t, view.Exiting)
}

func TestProcessEnderClaimEnd(t *testing.T) {
	live := table.NewTable[lifecycle.RunnerExit]()
	require.NoError(t, live.Add(session.Runner{ID: "r1", CurrentChatID: "t1"}))
	ender := newEnder(&fakeTerminal{}, live, &fakeExits{})
	claim, ok := ender.ClaimEnd("r1")
	require.True(t, ok)
	require.Equal(t, "r1", claim.Runner.ID)
	_, again := ender.ClaimEnd("r1")
	require.False(t, again)
	_, missing := ender.ClaimEnd("nope")
	require.False(t, missing)
}

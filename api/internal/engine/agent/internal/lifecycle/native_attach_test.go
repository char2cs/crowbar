package lifecycle_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
)

type attachCase struct {
	name       string
	turned     bool
	argv       []string
	busy       bool
	disconnect bool
	createErr  error
	wantErr    error
	wantFork   bool
	wantEnded  bool
}

func TestNativeAttachAttach(t *testing.T) {
	tests := []attachCase{
		{name: "forks the native view", turned: true, argv: []string{"codex", "resume"}, wantFork: true},
		{name: "no api connection", turned: true, argv: []string{"codex"}, disconnect: true},
		{name: "a turn runs", turned: true, argv: []string{"codex"}, busy: true, wantErr: fault.ErrBusy},
		{name: "conversation has not turned", argv: []string{"codex"}},
		{name: "provider declares no attach", turned: true},
		{name: "fork fails", turned: true, argv: []string{"codex"}, createErr: errors.New("no pty"), wantErr: errors.New("no pty"), wantEnded: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			attachAndVerify(t, tc)
		})
	}
}

func attachAndVerify(
	t *testing.T,
	tc attachCase,
) {
	t.Helper()
	w := newUnturnedNativeWorld(t, tc.argv)
	if tc.turned {
		w.seedTurn(t)
	}
	w.terminal.createErr = tc.createErr
	if tc.busy {
		w.running.Begin(nativeThread)
	}
	if tc.disconnect {
		w.conns.Drop(nativeRunner)
	}
	runner, _ := w.live.ByRunner(nativeRunner)

	err := w.attach.Attach(t.Context(), runner, func(
		int,
		string,
	) {
	})

	requireAttachErr(t, tc.wantErr, err)
	_, showing := w.attached.Get(nativeRunner)
	require.Equal(t, tc.wantFork, showing)
	require.Equal(t, tc.wantFork || tc.wantEnded, w.conn.Detached())
	require.Equal(t, tc.wantEnded, len(w.exits.reconciled) == 1)
	if tc.wantFork {
		require.Equal(t, session.SurfaceTerminal, w.surfaces.Get(nativeRunner))
	}
}

func requireAttachErr(
	t *testing.T,
	want error,
	got error,
) {
	t.Helper()
	if want == nil {
		require.NoError(t, got)
		return
	}
	require.ErrorContains(t, got, want.Error())
}

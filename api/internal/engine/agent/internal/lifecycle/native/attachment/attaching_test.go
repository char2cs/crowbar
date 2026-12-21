package attachment_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/require"
)

type attachCase struct {
	name       string
	turned     bool
	argv       []string
	busy       bool
	disconnect bool
	CreateErr  error
	wantErr    error
	wantFork   bool
	wantEnded  bool
}

func TestNativeAttachAttach(t *testing.T) {
	tests := []attachCase{
		{name: "forks the native view", turned: true, argv: []string{"codex", "resume"}, wantFork: true},
		{name: "no api connection", turned: true, argv: []string{"codex"}, disconnect: true},
		{name: "a turn runs", turned: true, argv: []string{"codex"}, busy: true, wantErr: record.ErrBusy},
		{name: "conversation has not turned", argv: []string{"codex"}},
		{name: "provider declares no attach", turned: true},
		{name: "fork fails", turned: true, argv: []string{"codex"}, CreateErr: errors.New("no pty"), wantErr: errors.New("no pty"), wantEnded: true},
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
	w.Terminal.CreateErr = tc.CreateErr
	if tc.busy {
		w.running.Begin(nativeThread)
	}
	if tc.disconnect {
		w.Conns.Drop(nativeRunner)
	}
	runner, _ := w.Live.ByRunner(nativeRunner)

	err := w.attach.Attach(t.Context(), runner, func(
		int,
		string,
	) {
	})

	requireAttachErr(t, tc.wantErr, err)
	_, showing := w.attached.Get(nativeRunner)
	require.Equal(t, tc.wantFork, showing)
	require.Equal(t, tc.wantFork || tc.wantEnded, w.conn.Detached())
	require.Equal(t, tc.wantEnded, len(w.Exits.Reconciled) == 1)
	if tc.wantFork {
		require.Equal(t, model.SurfaceTerminal, w.surfaces.Get(nativeRunner))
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

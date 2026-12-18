package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func shellRow(
	t *testing.T,
	body transcript.AliasLedgerShellBody,
) transcript.AliasLedgerRow {
	t.Helper()
	row, err := transcript.LedgerNewRow(transcript.LedgerKindShell, "T1", "", body)
	require.NoError(t, err)
	return row
}

func newShellstopStopper(
	t *testing.T,
	store *fakeLedger,
	prompts *fakePrompts,
) *lifecycle.ShellstopStopper {
	t.Helper()
	text := lifecycle.NewShellstopText(
		newCapabilities(session.SurfaceChat, &spawn.AliasDescriptor{}),
		&fakeCalls{ok: true, wire: "prompt", payload: map[string]string{"text": "kill sh-1"}},
		liveWith(t, []session.Runner{{ID: "r1", CurrentChatID: "t1"}}),
	)
	return lifecycle.NewShellstopStopper(store, text, prompts)
}

type shellstopStopperCase struct {
	name       string
	rows       []transcript.AliasLedgerRow
	submitErr  error
	wantErr    string
	wantSubmit int
	wantMarked bool
}

func (c shellstopStopperCase) run(
	t *testing.T,
) {
	t.Helper()
	store := storeWith(t, c.rows)
	prompts := &fakePrompts{err: c.submitErr}
	err := newShellstopStopper(t, store, prompts).Stop(context.Background(), "t1", "sh-1")
	requireFailure(t, err, c.wantErr)
	require.Len(t, prompts.texts, c.wantSubmit)
	st, err := store.State(context.Background(), "t1")
	require.NoError(t, err)
	shell, _ := st.ShellOf("sh-1")
	require.Equal(t, c.wantMarked, shell.Stopping)
}

func TestShellstopStopperStop(t *testing.T) {
	start := shellRow(t, transcript.AliasLedgerShellBody{Phase: "start", ShellID: "sh-1"})
	stopping := shellRow(t, transcript.AliasLedgerShellBody{Phase: transcript.LedgerShellStopping, ShellID: "sh-1"})
	ended := shellRow(t, transcript.AliasLedgerShellBody{Phase: "end", ShellID: "sh-1", Status: "finished"})
	tests := []shellstopStopperCase{
		{name: "unknown shell", wantErr: "not a running shell"},
		{name: "finished shell", rows: []transcript.AliasLedgerRow{start, ended}, wantErr: "not a running shell"},
		{name: "already stopping", rows: []transcript.AliasLedgerRow{start, stopping}, wantMarked: true},
		{name: "running shell is asked to stop and marked", rows: []transcript.AliasLedgerRow{start}, wantSubmit: 1, wantMarked: true},
		{name: "submit refused leaves it unmarked", rows: []transcript.AliasLedgerRow{start}, submitErr: errors.New("busy"), wantErr: "busy", wantSubmit: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}

func TestShellstopStopperStopRequestIDIsStablePerShell(t *testing.T) {
	ids := map[string]struct{}{}
	for range 2 {
		store := storeWith(t, []transcript.AliasLedgerRow{shellRow(t, transcript.AliasLedgerShellBody{Phase: "start", ShellID: "sh-1"})})
		prompts := &fakePrompts{}
		require.NoError(t, newShellstopStopper(t, store, prompts).Stop(context.Background(), "t1", "sh-1"))
		ids[prompts.requestID[0]] = struct{}{}
	}
	require.Len(t, ids, 1)
}

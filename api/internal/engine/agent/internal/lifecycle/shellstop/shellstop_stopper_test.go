package shellstop_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/compactfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/shellstop"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func shellRow(
	t *testing.T,
	body session.ShellBody,
) ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindShell, "T1", "", body)
	require.NoError(t, err)
	return row
}

func newShellstopStopper(
	t *testing.T,
	store *preparefix.FakeLedger,
	prompts *compactfix.FakePrompts,
) shellstop.Stopper {
	t.Helper()
	text := shellstop.NewText(
		capabilityfix.NewCapabilities(model.SurfaceChat, &spawn.AliasDescriptor{}),
		&compactfix.FakeCalls{Ok: true, Wire: "prompt", Payload: map[string]string{"text": "kill sh-1"}},
		resumefix.LiveWith(t, []model.Runner{{ID: "r1", CurrentChatID: "t1"}}),
	)
	return shellstop.NewStopper(store, text, prompts)
}

type shellstopStopperCase struct {
	name       string
	Rows       []ledger.Row
	submitErr  error
	wantErr    string
	wantSubmit int
	wantMarked bool
}

func (c shellstopStopperCase) run(
	t *testing.T,
) {
	t.Helper()
	store := haltfix.StoreWith(t, c.Rows)
	prompts := &compactfix.FakePrompts{Err: c.submitErr}
	err := newShellstopStopper(t, store, prompts).Stop(context.Background(), "t1", "sh-1")
	capabilityfix.RequireFailure(t, err, c.wantErr)
	require.Len(t, prompts.Texts, c.wantSubmit)
	st, err := store.State(context.Background(), "t1")
	require.NoError(t, err)
	shell, _ := st.ShellOf("sh-1")
	require.Equal(t, c.wantMarked, shell.Stopping)
}

func TestShellstopStopperStop(t *testing.T) {
	start := shellRow(t, session.ShellBody{Phase: "start", ShellID: "sh-1"})
	stopping := shellRow(t, session.ShellBody{Phase: session.ShellStopping, ShellID: "sh-1"})
	ended := shellRow(t, session.ShellBody{Phase: "end", ShellID: "sh-1", Status: "finished"})
	tests := []shellstopStopperCase{
		{name: "unknown shell", wantErr: "not a running shell"},
		{name: "finished shell", Rows: []ledger.Row{start, ended}, wantErr: "not a running shell"},
		{name: "already stopping", Rows: []ledger.Row{start, stopping}, wantMarked: true},
		{name: "running shell is asked to stop and marked", Rows: []ledger.Row{start}, wantSubmit: 1, wantMarked: true},
		{name: "submit refused leaves it unmarked", Rows: []ledger.Row{start}, submitErr: errors.New("busy"), wantErr: "busy", wantSubmit: 1},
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
		store := haltfix.StoreWith(t, []ledger.Row{shellRow(t, session.ShellBody{Phase: "start", ShellID: "sh-1"})})
		prompts := &compactfix.FakePrompts{}
		require.NoError(t, newShellstopStopper(t, store, prompts).Stop(context.Background(), "t1", "sh-1"))
		ids[prompts.RequestID[0]] = struct{}{}
	}
	require.Len(t, ids, 1)
}

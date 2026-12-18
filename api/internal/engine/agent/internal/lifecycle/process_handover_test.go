package lifecycle_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	threadattached "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/attached"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

type fakeExits struct {
	reconciled []string
	unheld     []string
	reason     string
	onUnheld   func(runnerID string)
}

func (e *fakeExits) Reconcile(
	_ context.Context,
	runnerID string,
) string {
	e.reconciled = append(e.reconciled, runnerID)
	return e.reason
}

func (e *fakeExits) EndUnheld(
	_ context.Context,
	runnerID string,
) {
	e.unheld = append(e.unheld, runnerID)
	if e.onUnheld != nil {
		e.onUnheld(runnerID)
	}
}

func (e *fakeExits) OnExit(
	_ string,
	_ string,
	_ string,
	_ lifecycle.ResumeWatch,
) (
	onExit func(int, string),
) {
	return func(
		_ int,
		_ string,
	) {
	}
}

func attachedViews(
	ids []string,
) (
	attached *threadattached.Attached[*spawn.AliasDescriptor],
) {
	attached = threadattached.NewAttached[*spawn.AliasDescriptor]()
	for _, id := range ids {
		attached.Set(id, threadattached.AttachedView[*spawn.AliasDescriptor]{TerminalSessionID: "v1"})
	}
	return attached
}

func TestProcessHandoverExitUnlessAnother(t *testing.T) {
	tests := []struct {
		name     string
		terminal string
		views    []string
		want     []string
	}{
		{name: "nothing else holds the runner", want: []string{"r1"}},
		{name: "its terminal still runs", terminal: "s1"},
		{name: "a native view shows it", views: []string{"r1"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			live := table.NewTable[lifecycle.RunnerExit]()
			require.NoError(t, live.Add(session.Runner{ID: "r1", CurrentChatID: "t1", TerminalSession: tc.terminal}))
			exits := &fakeExits{}
			handover := lifecycle.NewProcessHandover(newConns(), attachedViews(tc.views), live, exits)
			handover.ExitUnlessAnother(context.Background(), "r1")
			require.Equal(t, tc.want, exits.reconciled)
		})
	}
}

func TestProcessHandoverHandOverWithoutConnection(t *testing.T) {
	handover := lifecycle.NewProcessHandover(
		newConns(),
		threadattached.NewAttached[*spawn.AliasDescriptor](),
		table.NewTable[lifecycle.RunnerExit](),
		&fakeExits{},
	)
	handover.HandOver("missing")
	require.False(t, handover.HasAnother("missing"))
}

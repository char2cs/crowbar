package process_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/connfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/processfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func attachedViews(
	ids []string,
) (
	attached *thread.LiveAttached[*spawn.AliasDescriptor],
) {
	attached = thread.NewLiveAttached[*spawn.AliasDescriptor]()
	for _, id := range ids {
		attached.Set(id, thread.LiveAttachedView[*spawn.AliasDescriptor]{TerminalSessionID: "v1"})
	}
	return attached
}

func TestProcessHandoverExitUnlessAnother(t *testing.T) {
	tests := []struct {
		name     string
		Terminal string
		views    []string
		want     []string
	}{
		{name: "nothing else holds the runner", want: []string{"r1"}},
		{name: "its terminal still runs", Terminal: "s1"},
		{name: "a native view shows it", views: []string{"r1"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			live := thread.NewLiveTable[live.RunnerExit]()
			require.NoError(t, live.Add(model.Runner{ID: "r1", CurrentChatID: "t1", TerminalSession: tc.Terminal}))
			exits := &processfix.FakeExits{}
			handover := process.NewHandover(connfix.NewConns(), attachedViews(tc.views), live, exits)
			handover.ExitUnlessAnother(context.Background(), "r1")
			require.Equal(t, tc.want, exits.Reconciled)
		})
	}
}

func TestProcessHandoverHandOverWithoutConnection(t *testing.T) {
	handover := process.NewHandover(
		connfix.NewConns(),
		thread.NewLiveAttached[*spawn.AliasDescriptor](),
		thread.NewLiveTable[live.RunnerExit](),
		&processfix.FakeExits{},
	)
	handover.HandOver("missing")
	require.False(t, handover.HasAnother("missing"))
}

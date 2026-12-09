package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func TestPlanLaunchFreshThread(t *testing.T) {
	d := shippedDescriptor(t, "claude")
	launch, err := lifecycle.PlanLaunch(ledger.State{}, d)
	require.NoError(t, err)
	require.Empty(t, launch.ResumeID)
	steps, err := launch.Steps(d)
	require.NoError(t, err)
	require.Equal(t, launch.Assign != nil, len(steps) > 0)
}

func TestPlanLaunchResumesABoundSession(t *testing.T) {
	d := shippedDescriptor(t, "claude")
	row, err := ledger.Assign(ledger.State{}, d.ID, "sess-1")
	require.NoError(t, err)
	store := newFakeLedger()
	_, state, err := store.Append(context.Background(), "t1", row)
	require.NoError(t, err)
	conversation, _ := state.Conversation(d.ID)
	launch, err := lifecycle.PlanLaunch(state, d)
	require.NoError(t, err)
	require.Equal(t, conversation.Resumable(), launch.ResumeID == "sess-1")
}

func TestSpawnLaunchBind(t *testing.T) {
	d := shippedDescriptor(t, "claude")
	launch, err := lifecycle.PlanLaunch(ledger.State{}, d)
	require.NoError(t, err)
	store := newFakeLedger()
	require.NoError(t, launch.Bind(context.Background(), store, "t1"))
	require.NoError(t, launch.BindHandingRecord(context.Background(), store, "t1"))
	require.Equal(t, launch.Assign != nil, len(store.kinds()) > 0)
}

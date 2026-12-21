package prepare_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/surfacefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/prepare"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func TestPlanLaunchFreshThread(t *testing.T) {
	d := surfacefix.ShippedDescriptor(t, "claude")
	launch, err := prepare.PlanLaunch(ledger.State{}, d)
	require.NoError(t, err)
	require.Empty(t, launch.ResumeID)
	steps, err := prepare.LaunchSteps(launch, d)
	require.NoError(t, err)
	require.Equal(t, launch.Assign != nil, len(steps) > 0)
}

func TestPlanLaunchResumesABoundSession(t *testing.T) {
	d := surfacefix.ShippedDescriptor(t, "claude")
	row, err := session.Assign(ledger.State{}, d.ID, "sess-1")
	require.NoError(t, err)
	store := preparefix.NewFakeLedger()
	_, state, err := store.Append(context.Background(), "t1", row)
	require.NoError(t, err)
	conversation, _ := state.Conversation(d.ID)
	launch, err := prepare.PlanLaunch(state, d)
	require.NoError(t, err)
	require.Equal(t, conversation.Resumable(), launch.ResumeID == "sess-1")
}

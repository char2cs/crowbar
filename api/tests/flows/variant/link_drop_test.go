package variant_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fault"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestLiveNetDropCutsTheLinkThenReconnects(t *testing.T) {
	rig := newLiveRig(t)
	ctx := context.Background()
	session := rig.open(t, liveJob(scenario.SurfaceAPI, scenario.VariantNetDrop))
	pairs := len(rig.pairings())
	require.NoError(t, session.Faults.Inject(ctx, scenario.Fault{Kind: scenario.FaultNetDrop}))
	require.Greater(t, len(rig.pairings()), pairs)
	frame, err := session.Link.ReadUntil(ctx, "ready", time.Now().Add(time.Minute))
	require.NoError(t, err)
	require.Equal(t, "ready", frame.Event)
	require.NoError(t, session.Close(ctx))
	require.Empty(t, rig.leftovers())
}

func TestLiveNetDropIsOnlyWiredForItsVariant(t *testing.T) {
	rig := newLiveRig(t)
	session := rig.open(t, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))
	require.ErrorIs(t, session.Faults.Inject(context.Background(), scenario.Fault{Kind: scenario.FaultNetDrop}), fault.ErrNoHandler)
	require.NoError(t, session.Close(context.Background()))
}

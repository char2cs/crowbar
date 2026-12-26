package live_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fault"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/liverig"
)

func TestLiveNetDropCutsTheLinkThenReconnects(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	ctx := context.Background()
	session := rig.Open(t, liverig.LiveJob(kind.SurfaceAPI, condition.VariantNetDrop))
	pairs := len(rig.Pairings())
	require.NoError(t, session.Faults.Inject(ctx, condition.Fault{Kind: condition.FaultNetDrop}))
	require.Greater(t, len(rig.Pairings()), pairs)
	frame, err := session.Link.ReadUntil(ctx, "ready", time.Now().Add(time.Minute))
	require.NoError(t, err)
	require.Equal(t, "ready", frame.Event)
	require.NoError(t, session.Close(ctx))
	require.Empty(t, rig.Leftovers())
}

func TestLiveNetDropIsOnlyWiredForItsVariant(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	session := rig.Open(t, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
	require.ErrorIs(t, session.Faults.Inject(context.Background(), condition.Fault{Kind: condition.FaultNetDrop}), fault.ErrNoHandler)
	require.NoError(t, session.Close(context.Background()))
}

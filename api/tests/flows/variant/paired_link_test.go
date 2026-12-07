package variant_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestLinkDoesRequestsAndReadsTheStream(t *testing.T) {
	rig := newLiveRig(t)
	ctx := context.Background()
	session, err := variant.NewLive(rig.config()).Open(ctx, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))
	require.NoError(t, err)
	request, err := session.Resolver.Resolve(session.Version, variant.ActionExtensionEnable, map[string]any{"id": "sample"})
	require.NoError(t, err)
	response, err := session.Link.Do(ctx, request)
	require.NoError(t, err)
	require.Equal(t, 200, response.Status)
	frame, err := session.Link.ReadUntil(ctx, "ready", time.Now().Add(time.Minute))
	require.NoError(t, err)
	require.Equal(t, "ready", frame.Event)
	require.NoError(t, session.Close(ctx))
}

func TestLinkReopenFailureKeepsTheCurrentConnection(t *testing.T) {
	rig := newLiveRig(t)
	ctx := context.Background()
	session, err := variant.NewLive(rig.config()).Open(ctx, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))
	require.NoError(t, err)
	rig.mu.Lock()
	rig.refuse = true
	rig.mu.Unlock()
	require.ErrorIs(t, session.Link.Reopen(ctx), client.ErrPairRefused)
	_, err = session.Link.ReadUntil(ctx, "ready", time.Now().Add(time.Minute))
	require.NoError(t, err)
	require.NoError(t, session.Close(ctx))
}

func TestLinkReadTimesOutWithoutTheEvent(t *testing.T) {
	rig := newLiveRig(t)
	ctx := context.Background()
	session, err := variant.NewLive(rig.config()).Open(ctx, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))
	require.NoError(t, err)
	_, err = session.Link.ReadUntil(ctx, "never", time.Now().Add(100*time.Millisecond))
	require.ErrorIs(t, err, client.ErrEventNotSeen)
	require.NoError(t, session.Close(ctx))
}

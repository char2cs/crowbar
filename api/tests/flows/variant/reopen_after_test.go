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

func TestRestartFaultReconnectsTheLinkToTheNewEngine(t *testing.T) {
	rig := newLiveRig(t)
	rig.successor = newLiveRig(t)
	ctx := context.Background()
	session := rig.open(t, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))
	require.Empty(t, rig.successor.pairings())
	require.NoError(t, session.Faults.Inject(ctx, scenario.Fault{Kind: scenario.FaultRestart}))
	require.Len(t, rig.successor.pairings(), 1)
	request, err := session.Resolver.Resolve(session.Version, variant.ActionExtensionEnable, map[string]any{"id": "sample"})
	require.NoError(t, err)
	_, err = session.Link.Do(ctx, request)
	require.NoError(t, err)
	require.Contains(t, rig.successor.seen(), "enable:sample")
	require.NotContains(t, rig.seen(), "enable:sample")
	frame, err := session.Link.ReadUntil(ctx, "ready", time.Now().Add(time.Minute))
	require.NoError(t, err)
	require.Equal(t, "ready", frame.Event)
	require.NoError(t, session.Close(ctx))
	require.Len(t, rig.engines, 2)
	require.True(t, rig.engines[1].stopped)
}

func TestRestartFaultReportsALinkThatCannotReconnect(t *testing.T) {
	rig := newLiveRig(t)
	ctx := context.Background()
	session := rig.open(t, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))
	rig.mu.Lock()
	rig.refuse = true
	rig.mu.Unlock()
	require.ErrorIs(t, session.Faults.Inject(ctx, scenario.Fault{Kind: scenario.FaultRestart}), client.ErrPairRefused)
	require.NoError(t, session.Close(ctx))
}

const corruptedChat = "7a110000-0000-4000-8000-000000000022"

func TestCorruptLedgerFaultFailureNamesTheChat(t *testing.T) {
	rig := newLiveRig(t)
	ctx := context.Background()
	session := rig.open(t, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))

	err := session.Faults.Inject(ctx, scenario.Fault{Kind: scenario.FaultCorruptLedger, On: corruptedChat})

	require.ErrorContains(t, err, "inject fault: corrupt ledger of "+corruptedChat)
	require.NoError(t, session.Close(ctx))
}

func TestCorruptLedgerFaultFailureDoesNotReopenTheLink(t *testing.T) {
	rig := newLiveRig(t)
	rig.successor = newLiveRig(t)
	ctx := context.Background()
	session := rig.open(t, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))

	require.Error(t, session.Faults.Inject(ctx, scenario.Fault{Kind: scenario.FaultCorruptLedger, On: corruptedChat}))

	require.Empty(t, rig.successor.pairings())
	require.NoError(t, session.Close(ctx))
}

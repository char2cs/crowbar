package channel_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/liverig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
)

func TestRestartFaultReconnectsTheLinkToTheNewEngine(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	rig.Successor = liverig.NewLiveRig(t)
	ctx := context.Background()
	session := rig.Open(t, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
	require.Empty(t, rig.Successor.Pairings())
	require.NoError(t, session.Faults.Inject(ctx, condition.Fault{Kind: condition.FaultRestart}))
	require.Len(t, rig.Successor.Pairings(), 1)
	request, err := session.Resolver.Resolve(session.Version, refuse.ActionExtensionEnable, map[string]any{"id": "sample"})
	require.NoError(t, err)
	_, err = session.Link.Do(ctx, request)
	require.NoError(t, err)
	require.Contains(t, rig.Successor.Seen(), "enable:sample")
	require.NotContains(t, rig.Seen(), "enable:sample")
	frame, err := session.Link.ReadUntil(ctx, "ready", time.Now().Add(time.Minute))
	require.NoError(t, err)
	require.Equal(t, "ready", frame.Event)
	require.NoError(t, session.Close(ctx))
	require.Len(t, rig.Engines, 2)
	require.True(t, rig.Engines[1].Stopped)
}

func TestRestartFaultReportsALinkThatCannotReconnect(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	ctx := context.Background()
	session := rig.Open(t, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
	rig.Mu.Lock()
	rig.Refuse = true
	rig.Mu.Unlock()
	require.ErrorIs(t, session.Faults.Inject(ctx, condition.Fault{Kind: condition.FaultRestart}), client.ErrPairRefused)
	require.NoError(t, session.Close(ctx))
}

const corruptedChat = "7a110000-0000-4000-8000-000000000022"

func TestCorruptLedgerFaultFailureNamesTheChat(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	ctx := context.Background()
	session := rig.Open(t, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))

	err := session.Faults.Inject(ctx, condition.Fault{Kind: condition.FaultCorruptLedger, On: corruptedChat})

	require.ErrorContains(t, err, "inject fault: corrupt ledger of "+corruptedChat)
	require.NoError(t, session.Close(ctx))
}

func TestCorruptLedgerFaultFailureDoesNotReopenTheLink(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	rig.Successor = liverig.NewLiveRig(t)
	ctx := context.Background()
	session := rig.Open(t, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))

	require.Error(t, session.Faults.Inject(ctx, condition.Fault{Kind: condition.FaultCorruptLedger, On: corruptedChat}))

	require.Empty(t, rig.Successor.Pairings())
	require.NoError(t, session.Close(ctx))
}

package channel_test

import (
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/liverig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/live"
	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
)

func TestLinkDoesRequestsAndReadsTheStream(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	ctx := context.Background()
	session, err := live.NewLive(rig.Config()).Open(ctx, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
	require.NoError(t, err)
	request, err := session.Resolver.Resolve(session.Version, refuse.ActionExtensionEnable, map[string]any{"id": "sample"})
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
	rig := liverig.NewLiveRig(t)
	ctx := context.Background()
	session, err := live.NewLive(rig.Config()).Open(ctx, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
	require.NoError(t, err)
	rig.Mu.Lock()
	rig.Refuse = true
	rig.Mu.Unlock()
	require.ErrorIs(t, session.Streams.Reopen(ctx), client.ErrPairRefused)
	_, err = session.Link.ReadUntil(ctx, "ready", time.Now().Add(time.Minute))
	require.NoError(t, err)
	require.NoError(t, session.Close(ctx))
}

func TestLinkReadTimesOutWithoutTheEvent(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	ctx := context.Background()
	session, err := live.NewLive(rig.Config()).Open(ctx, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
	require.NoError(t, err)
	_, err = session.Link.ReadUntil(ctx, "never", time.Now().Add(100*time.Millisecond))
	require.ErrorIs(t, err, client.ErrEventNotSeen)
	require.NoError(t, session.Close(ctx))
}

func TestLinkOnTheDevelopEngineNeverPairs(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	ctx := context.Background()
	config := rig.Config()
	config.Version = daemon.V0
	config.Resolver = binding.New(map[daemon.APIVersion]binding.Table{daemon.V0: liverig.Tables()[daemon.V1]})
	session, err := live.NewLive(config).Open(ctx, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
	require.NoError(t, err)
	require.Empty(t, rig.Pairings())
	_, err = session.Link.ReadUntil(ctx, "ready", time.Now().Add(time.Minute))
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		return slices.Contains(rig.Seen(), "stream:{\"op\":\"sub\",\"scope\":\"projects\"}\n")
	}, time.Minute, time.Millisecond)
	require.NoError(t, session.Close(ctx))
}

func TestLinkSubscribesToEachScopeOnceAndAgainAfterAReopen(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	ctx := context.Background()
	session, err := live.NewLive(rig.Config()).Open(ctx, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
	require.NoError(t, err)
	chatSub := "stream:{\"op\":\"sub\",\"scope\":\"chat:t1\"}\n"
	count := func() int {
		return len(slices.DeleteFunc(rig.Seen(), func(route string) bool { return route != chatSub }))
	}
	require.NoError(t, session.Streams.Subscribe("chat:t1"))
	require.NoError(t, session.Streams.Subscribe("chat:t1"))
	require.Eventually(t, func() bool { return count() == 1 }, time.Minute, time.Millisecond)
	require.NoError(t, session.Streams.Reopen(ctx))
	require.Eventually(t, func() bool { return count() == 2 }, time.Minute, time.Millisecond)
	require.NoError(t, session.Close(ctx))
}

func TestLinkOnTheRefactoredEngineSubscribesToNothing(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	ctx := context.Background()
	session, err := live.NewLive(rig.Config()).Open(ctx, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
	require.NoError(t, err)
	require.NoError(t, session.Close(ctx))
	for _, route := range rig.Seen() {
		require.NotContains(t, route, "stream:")
	}
}

func TestLinkOnAUnixSocketNeverPairs(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	socket := filepath.Join(testkit.ShortDir(t), "engine.sock")
	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(t.Context(), "unix", socket)
	require.NoError(t, err)
	server := &http.Server{Handler: rig.Serve(), ReadHeaderTimeout: time.Minute}
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	t.Cleanup(func() {
		require.NoError(t, server.Close())
		require.ErrorIs(t, <-served, http.ErrServerClosed)
	})
	rig.Address = "unix://" + socket
	config := rig.Config()
	require.NoError(t, os.WriteFile(config.Binary.Path, []byte("#!/bin/sh\n"+testkit.PathsBranch+"echo 'device connections are off' >&2\nexit 1\n"), 0o700))
	ctx := context.Background()
	session, err := live.NewLive(config).Open(ctx, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
	require.NoError(t, err)
	require.Empty(t, rig.Pairings())
	require.NoError(t, session.Close(ctx))
}

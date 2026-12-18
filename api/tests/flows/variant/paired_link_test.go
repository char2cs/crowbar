package variant_test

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
	require.ErrorIs(t, session.Streams.Reopen(ctx), client.ErrPairRefused)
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

func TestLinkOnTheDevelopEngineNeverPairs(t *testing.T) {
	rig := newLiveRig(t)
	ctx := context.Background()
	config := rig.config()
	config.Version = daemon.V0
	config.Resolver = binding.New(map[daemon.APIVersion]binding.Table{daemon.V0: tables()[daemon.V1]})
	session, err := variant.NewLive(config).Open(ctx, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))
	require.NoError(t, err)
	require.Empty(t, rig.pairings())
	_, err = session.Link.ReadUntil(ctx, "ready", time.Now().Add(time.Minute))
	require.NoError(t, err)
	require.NoError(t, session.Close(ctx))
	require.Contains(t, rig.seen(), "stream:{\"op\":\"sub\",\"scope\":\"projects\"}\n")
}

func TestLinkSubscribesToEachScopeOnceAndAgainAfterAReopen(t *testing.T) {
	rig := newLiveRig(t)
	ctx := context.Background()
	session, err := variant.NewLive(rig.config()).Open(ctx, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))
	require.NoError(t, err)
	chatSub := "stream:{\"op\":\"sub\",\"scope\":\"chat:t1\"}\n"
	count := func() int {
		return len(slices.DeleteFunc(rig.seen(), func(route string) bool { return route != chatSub }))
	}
	require.NoError(t, session.Streams.Subscribe("chat:t1"))
	require.NoError(t, session.Streams.Subscribe("chat:t1"))
	require.Eventually(t, func() bool { return count() == 1 }, time.Minute, time.Millisecond)
	require.NoError(t, session.Streams.Reopen(ctx))
	require.Eventually(t, func() bool { return count() == 2 }, time.Minute, time.Millisecond)
	require.NoError(t, session.Close(ctx))
}

func TestLinkOnTheRefactoredEngineSubscribesToNothing(t *testing.T) {
	rig := newLiveRig(t)
	ctx := context.Background()
	session, err := variant.NewLive(rig.config()).Open(ctx, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))
	require.NoError(t, err)
	require.NoError(t, session.Close(ctx))
	for _, route := range rig.seen() {
		require.NotContains(t, route, "stream:")
	}
}

func TestLinkOnAUnixSocketNeverPairs(t *testing.T) {
	rig := newLiveRig(t)
	socket := filepath.Join(t.TempDir(), "engine.sock")
	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(t.Context(), "unix", socket)
	require.NoError(t, err)
	server := &http.Server{Handler: rig.serve(), ReadHeaderTimeout: time.Minute}
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	t.Cleanup(func() {
		require.NoError(t, server.Close())
		require.ErrorIs(t, <-served, http.ErrServerClosed)
	})
	rig.address = "unix://" + socket
	config := rig.config()
	require.NoError(t, os.WriteFile(config.Binary.Path, []byte("#!/bin/sh\necho 'device connections are off' >&2\nexit 1\n"), 0o700))
	ctx := context.Background()
	session, err := variant.NewLive(config).Open(ctx, liveJob(scenario.SurfaceAPI, scenario.VariantSteady))
	require.NoError(t, err)
	require.Empty(t, rig.pairings())
	require.NoError(t, session.Close(ctx))
}

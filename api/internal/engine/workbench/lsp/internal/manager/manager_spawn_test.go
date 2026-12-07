package manager

import (
	"context"
	"os/exec"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
)

func TestManager_SpawnExecNotFoundMapsToErrNoServer(
	t *testing.T,
) {
	spawn := func(
		_ context.Context,
		_ registry.ServerSpec,
		_ string,
	) (
		*fakeServer,
		error,
	) {
		return nil, exec.ErrNotFound
	}
	m := New(registry.New(nil), spawn, installedLookPath())

	_, err := m.ServerForFile(context.Background(), "a", "/repo", "main.go")

	require.ErrorIs(t, err, ErrNoServer)
}

func TestManager_ConcurrentSpawnLoserIsClosedAndWinnerShared(
	t *testing.T,
) {
	winner := &fakeServer{}
	loser := &fakeServer{}
	loserStarted := make(chan struct{})
	releaseLoser := make(chan struct{})
	var calls int
	var callsMu sync.Mutex
	spawn := func(
		_ context.Context,
		_ registry.ServerSpec,
		_ string,
	) (
		*fakeServer,
		error,
	) {
		callsMu.Lock()
		calls++
		first := calls == 1
		callsMu.Unlock()
		if !first {
			return winner, nil
		}
		close(loserStarted)
		<-releaseLoser
		return loser, nil
	}
	m := New(registry.New(nil), spawn, installedLookPath())
	ctx := context.Background()

	type result struct {
		srv *fakeServer
		err error
	}
	slow := make(chan result, 1)
	go func() {
		srv, err := m.ServerForFile(ctx, "a", "/repo", "main.go")
		slow <- result{srv, err}
	}()
	<-loserStarted
	fast, err := m.ServerForFile(ctx, "a", "/repo", "main.go")
	require.NoError(t, err)
	close(releaseLoser)
	got := <-slow

	require.NoError(t, got.err)
	assert.Same(t, winner, fast)
	assert.Same(t, winner, got.srv)
	assert.Equal(t, 1, loser.closeCount())
	assert.Equal(t, 0, winner.closeCount())
}

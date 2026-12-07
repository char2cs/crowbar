package manager

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type releasedLog struct {
	mu   sync.Mutex
	keys []string
}

func (r *releasedLog) record(
	cwd string,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.keys = append(r.keys, cwd)
}

func (r *releasedLog) all() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.keys...)
}

func TestManager_ReleaseClosesOnlyWhenTheLastReferenceGoes(
	t *testing.T,
) {
	h := &harness{}
	m := newTestManager(h)
	ctx := context.Background()
	_, err := m.ServerForFile(ctx, "a", "/repo", "main.go")
	require.NoError(t, err)
	m.Acquire("a", "go")
	m.Acquire("a", "go")
	srv := h.servers()[0]

	m.Release(ctx, "a", "go")
	m.Release(ctx, "a", "go")
	assert.Equal(t, 0, srv.closeCount())

	m.Release(ctx, "a", "go")
	assert.Equal(t, 1, srv.closeCount())
}

func TestManager_UnknownEntriesAreNoOps(
	t *testing.T,
) {
	h := &harness{}
	m := newTestManager(h)
	var released releasedLog
	m.OnReleaseEmpty(released.record)
	ctx := context.Background()

	m.Acquire("ghost", "go")
	m.Release(ctx, "ghost", "go")
	m.ReleaseWorkspace(ctx, "ghost")

	assert.Empty(t, h.servers())
	assert.Empty(t, released.all())
}

func TestManager_OnReleaseEmptyFiresWhenTheLastServerOfAKeyLeaves(
	t *testing.T,
) {
	h := &harness{}
	m := newTestManager(h)
	var released releasedLog
	m.OnReleaseEmpty(released.record)
	ctx := context.Background()
	_, err := m.ServerForFile(ctx, "a", "/repo", "main.go")
	require.NoError(t, err)
	_, err = m.ServerForFile(ctx, "a", "/repo", "app.ts")
	require.NoError(t, err)

	m.Release(ctx, "a", "go")
	assert.Empty(t, released.all())

	m.Release(ctx, "a", "typescript")
	assert.Equal(t, []string{"a"}, released.all())
}

func TestManager_ServerExitEvictsAndNextRequestRespawns(
	t *testing.T,
) {
	h := &harness{}
	m := newTestManager(h)
	var released releasedLog
	m.OnReleaseEmpty(released.record)
	ctx := context.Background()
	first, err := m.ServerForFile(ctx, "a", "/repo", "main.go")
	require.NoError(t, err)

	first.exit()
	first.exit()
	second, err := m.ServerForFile(ctx, "a", "/repo", "util.go")
	require.NoError(t, err)

	assert.Equal(t, 1, first.closeCount())
	assert.NotSame(t, first, second)
	assert.Len(t, h.servers(), 2)
	assert.Equal(t, []string{"a"}, released.all())
}

func TestManager_ReleaseWorkspaceClosesEveryServerOfTheKey(
	t *testing.T,
) {
	h := &harness{}
	m := newTestManager(h)
	var released releasedLog
	m.OnReleaseEmpty(released.record)
	ctx := context.Background()
	_, err := m.ServerForFile(ctx, "a", "/repo", "main.go")
	require.NoError(t, err)
	m.Acquire("a", "go")
	_, err = m.ServerForFile(ctx, "a", "/repo", "app.ts")
	require.NoError(t, err)
	_, err = m.ServerForFile(ctx, "b", "/repo2", "main.go")
	require.NoError(t, err)
	servers := h.servers()

	m.ReleaseWorkspace(ctx, "a")

	assert.Equal(t, 1, servers[0].closeCount())
	assert.Equal(t, 1, servers[1].closeCount())
	assert.Equal(t, 0, servers[2].closeCount())
	assert.Equal(t, []string{"a"}, released.all())
	_, err = m.ServerForFile(ctx, "a", "/repo", "main.go")
	require.NoError(t, err)
	assert.Len(t, h.servers(), 4)
}

func TestManager_ShutdownClosesEveryServer(
	t *testing.T,
) {
	h := &harness{}
	m := newTestManager(h)
	ctx := context.Background()
	for _, target := range [][2]string{{"a", "main.go"}, {"a", "app.ts"}, {"b", "main.go"}} {
		_, err := m.ServerForFile(ctx, target[0], "/repo", target[1])
		require.NoError(t, err)
	}

	m.Shutdown(ctx)

	for _, srv := range h.servers() {
		assert.Equal(t, 1, srv.closeCount())
	}
}

func TestManager_ConcurrentAcquireAndRelease(
	t *testing.T,
) {
	h := &harness{}
	m := newTestManager(h)
	ctx := context.Background()
	_, err := m.ServerForFile(ctx, "a", "/repo", "main.go")
	require.NoError(t, err)

	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			m.Acquire("a", "go")
			m.Release(ctx, "a", "go")
		})
	}
	wg.Wait()

	assert.Equal(t, 0, h.servers()[0].closeCount())
}

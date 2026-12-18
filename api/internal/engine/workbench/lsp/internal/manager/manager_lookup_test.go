package manager

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
)

func TestManager_ServerForFileSharesOneServerPerKeyAndLanguage(
	t *testing.T,
) {
	tests := []struct {
		name      string
		first     [2]string
		second    [2]string
		wantSpawn int
		wantSame  bool
	}{
		{"same key and language", [2]string{"a", "main.go"}, [2]string{"a", "util.go"}, 1, true},
		{"same key other language", [2]string{"a", "main.go"}, [2]string{"a", "app.ts"}, 2, false},
		{"other key same language", [2]string{"a", "main.go"}, [2]string{"b", "main.go"}, 2, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &harness{}
			m := newTestManager(h)
			ctx := context.Background()

			one, err := m.ServerForFile(ctx, tt.first[0], "/repo", tt.first[1])
			require.NoError(t, err)
			two, err := m.ServerForFile(ctx, tt.second[0], "/repo", tt.second[1])
			require.NoError(t, err)

			assert.Len(t, h.servers(), tt.wantSpawn)
			assert.Equal(t, tt.wantSame, one == two)
		})
	}
}

func TestManager_ServerForFileInitializesAtTheWorktree(
	t *testing.T,
) {
	h := &harness{}
	m := newTestManager(h)

	_, err := m.ServerForFile(context.Background(), "chat-cwd", "/chat/wt", "main.go")
	require.NoError(t, err)

	assert.Equal(t, "/chat/wt", h.servers()[0].initRoot)
}

func TestManager_ServerForFileFailures(
	t *testing.T,
) {
	tests := []struct {
		name      string
		file      string
		harness   *harness
		lookPath  launch.LookPath
		wantIs    error
		wantSpawn int
	}{
		{"no registry spec", "file.unknownext", &harness{}, foundLookPath, ErrNoServer, 0},
		{"binary not installed", "main.go", &harness{}, missingLookPath, ErrNoServer, 0},
		{"spawn fails", "main.go", &harness{spawnErr: assert.AnError}, foundLookPath, assert.AnError, 0},
		{"initialize fails", "main.go", &harness{initErr: assert.AnError}, foundLookPath, assert.AnError, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(registry.New(nil), tt.harness.spawn, tt.lookPath)

			_, err := m.ServerForFile(context.Background(), "a", "/repo", tt.file)

			require.ErrorIs(t, err, tt.wantIs)
			assertAllClosed(t, tt.harness.servers(), tt.wantSpawn)
		})
	}
}

func assertAllClosed(
	t *testing.T,
	servers []*fakeServer,
	wantCount int,
) {
	t.Helper()
	require.Len(t, servers, wantCount)
	for _, srv := range servers {
		assert.Equal(t, 1, srv.closeCount())
	}
}

func TestManager_RunningServerForFile(
	t *testing.T,
) {
	h := &harness{}
	m := newTestManager(h)
	ctx := context.Background()

	_, err := m.RunningServerForFile("a", "file.unknownext")
	require.ErrorIs(t, err, ErrNoServer)
	_, err = m.RunningServerForFile("a", "main.go")
	require.ErrorIs(t, err, ErrNoServer)
	assert.Empty(t, h.servers())

	started, err := m.ServerForFile(ctx, "a", "/repo", "main.go")
	require.NoError(t, err)
	running, err := m.RunningServerForFile("a", "main.go")
	require.NoError(t, err)
	assert.Same(t, started, running)

	m.Release(ctx, "a", "go")
	assert.Equal(t, 1, started.closeCount())
}

func TestManager_StatusFollowsInstallAndPool(
	t *testing.T,
) {
	h := &harness{}
	lookPath := &switchableLookPath{}
	m := New(registry.New(nil), h.spawn, lookPath.find)
	ctx := context.Background()

	assert.Equal(t, domlsp.ServerUnsupported, m.Status("a", "README").State)

	status := m.Status("a", "main.go")
	assert.Equal(t, domlsp.ServerNotInstalled, status.State)
	assert.Equal(t, "gopls", status.Command)
	assert.Equal(t, "go", status.LanguageID)

	lookPath.installed = true
	assert.Equal(t, domlsp.ServerStopped, m.Status("a", "main.go").State)

	_, err := m.ServerForFile(ctx, "a", "/repo", "main.go")
	require.NoError(t, err)
	assert.Equal(t, domlsp.ServerRunning, m.Status("a", "main.go").State)
	assert.Equal(t, domlsp.ServerStopped, m.Status("b", "main.go").State)

	m.Release(ctx, "a", "go")
	assert.Equal(t, domlsp.ServerStopped, m.Status("a", "main.go").State)
}

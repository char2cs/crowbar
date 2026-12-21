package app_test

import (
	"io"
	"log/slog"
	"os"
	"testing"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter"
	adapterextension "github.com/char2cs/crowbar/api/internal/adapter/extension"
	"github.com/char2cs/crowbar/api/internal/app"
	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/engine"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/local"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

func TestNew_WiresExtensionFlows(t *testing.T) {
	container := newContainer(t)

	assertWired(t, reflectOf(container.Flows.Extension), "Extension")
}

func TestEnableCancelsAQueuedUninstall(t *testing.T) {
	home := t.TempDir()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	adapters, err := adapter.New(adapter.WithHomeDir(t.TempDir()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = adapters.Close() })
	repos, err := app.NewRepositories(t.Context(), adapters, wallClock{})
	require.NoError(t, err)
	t.Cleanup(repos.Close)
	db := adapters.Store(adapter.Extension)
	records, err := adapterextension.NewDocuments(db, "registry_records", func(r registry.Record) domainextension.ID { return r.ID })
	require.NoError(t, err)
	books, err := adapterextension.NewDocuments(db, "registry_books", func(b registry.Book) domainextension.ID { return b.Extension })
	require.NoError(t, err)
	reg := registry.New(records, books, nil)
	state, err := os.OpenRoot(t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { _ = state.Close() })
	host := extension.New(t.Context(), wire.Ports{Registry: reg, Logger: logger, Home: home, State: state})
	t.Cleanup(func() { _ = host.Process.Shutdown(t.Context()) })
	container, err := app.New(app.Inputs{
		Repositories: repos,
		Engines:      &engine.Container{Agents: &agent.Agent{}, Extensions: host, MCP: mcp.New("test")},
		Registry:     reg,
		Toolset:      toolset.New(registry.NewToolServers(reg)),
		Clock:        wallClock{},
		Identifiers:  fixedIDs{},
		Files:        osFiles{},
		Home:         t.TempDir(),
		StateRoot:    t.TempDir(),
	})
	require.NoError(t, err)
	local := local.New(home, "", logger)
	require.NoError(t, local.Queueing.RequestUninstall("alpha", "1.0.0", "d"))
	incoming := host.Display.Local()
	queued, err := incoming.Inbox.Pending(t.Context())
	require.NoError(t, err)
	require.Len(t, queued, 1)

	require.Error(t, container.Usecases.ExtensionPower.Enable(t.Context(), "alpha"))

	left, err := incoming.Inbox.Pending(t.Context())
	require.NoError(t, err)
	assert.Empty(t, left)
}

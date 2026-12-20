package writer

import (
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter"
	foldermigrate "github.com/char2cs/crowbar/api/internal/app/repository/folder/migrate"
	"github.com/char2cs/crowbar/api/internal/app/repository/space/importer"
	"github.com/char2cs/crowbar/api/internal/core/home"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/internal/agent"
	"github.com/char2cs/crowbar/api/internal/internal/data"
	"github.com/char2cs/crowbar/api/internal/internal/engine"
	"github.com/char2cs/crowbar/api/internal/internal/event"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
	"github.com/char2cs/crowbar/api/internal/internal/system"
	"github.com/char2cs/crowbar/api/internal/option"
)

func openLayers(
	t *testing.T,
) stack.Layers {
	t.Helper()
	h, err := home.At(t.TempDir())
	require.NoError(t, err)
	env := stack.Env{
		Config:     option.Config{Clock: system.NewClock(), Budget: system.NewClock()},
		Home:       h,
		Address:    "unix://" + h.Socket(),
		CrowbarBin: "/bin/crowbar",
		Clock:      system.NewClock(),
		Logger:     slog.Default(),
	}
	opened, err := stack.Open(t.Context(), env, []stack.Step{
		{Name: "adapter", Open: stack.Plain(data.OpenAdapter)},
		{Name: "bus", Open: stack.Plain(event.OpenBus)},
		{Name: "repositories", Open: data.OpenRepositories},
		{Name: "workbench", Open: stack.Plain(engine.OpenWorkbench)},
		{Name: "registry", Open: stack.Plain(engine.OpenRegistry)},
		{Name: "toolset", Open: stack.Plain(engine.OpenToolset)},
		{Name: "agent", Open: agent.Open},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = opened.Close(context.Background()) })
	return opened.Layers
}

func spacesOf(
	t *testing.T,
	in stack.Layers,
) Spaces {
	t.Helper()
	imported, err := importer.New(in.Adapters.Store(adapter.Space))
	require.NoError(t, err)
	return Spaces{Importer: imported, Folders: foldermigrate.NewImporter(in.Repos.Folder)}
}

func seedImportedFolder(
	t *testing.T,
	in stack.Layers,
	id string,
) {
	t.Helper()
	session, err := spacesOf(t, in).Open(t.Context(), in.Adapters.Home())
	require.NoError(t, err)
	user, err := domainfolder.New(id, "imported-space", domainfolder.UserOwner(), "")
	require.NoError(t, err)
	user.Style.Label = id
	require.NoError(t, session.PutSpace(t.Context(), space.Space{ID: "imported-space", Name: "Imported", Root: t.TempDir()}))
	require.NoError(t, session.PutFolder(t.Context(), user))
}

func TestSpaces_PutSpaceAndFolder(t *testing.T) {
	built := openLayers(t)

	seedImportedFolder(t, built, "spaces-folder")

	got, err := built.Repos.SpaceReader.Get(t.Context(), "imported-space")
	require.NoError(t, err)
	assert.Equal(t, "Imported", got.Name)
	tree, err := built.Repos.Folder.Tree(t.Context(), "imported-space")
	require.NoError(t, err)
	_, found := tree.Tree.Folder("spaces-folder")
	assert.True(t, found)
}

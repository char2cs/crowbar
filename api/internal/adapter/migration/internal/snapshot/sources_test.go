package snapshot

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/row"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
)

var errBroken = errors.New("broken source")

type fakeSources struct {
	home   Home
	failAt string
}

func (f fakeSources) fail(
	name string,
) (
	err error,
) {
	if f.failAt == name {
		return errBroken
	}
	return nil
}

func (f fakeSources) Projects(
	context.Context,
) (
	[]workspace.Project,
	error,
) {
	return f.home.Projects, f.fail("projects")
}

func (f fakeSources) Workspaces(
	context.Context,
) (
	[]workspace.Workspace,
	error,
) {
	return f.home.Workspaces, f.fail("workspaces")
}

func (f fakeSources) Repos(
	context.Context,
) (
	[]workspace.Repository,
	error,
) {
	return f.home.Repos, f.fail("repos")
}

func (f fakeSources) Chats(
	context.Context,
) (
	[]chat.Chat,
	[]string,
	error,
) {
	return f.home.Chats, f.home.UnreadChats, f.fail("chats")
}

func (f fakeSources) Nodes(
	context.Context,
) (
	[]node.Node,
	error,
) {
	return f.home.Nodes, f.fail("nodes")
}

func (f fakeSources) Folders(
	context.Context,
) (
	[]node.Folder,
	error,
) {
	return f.home.Folders, f.fail("folders")
}

func (f fakeSources) sources() Sources {
	return Sources{Records: f, Placements: f, Folders: f}
}

func TestReadLegacy_ClassifiesWhatTheSourcesHold(t *testing.T) {
	h := baseHome()
	h.Chats = []chat.Chat{{ID: "c1", Workspace: "home1"}}

	got, err := Read(context.Background(), fakeSources{home: h}.sources())

	require.NoError(t, err)
	assert.Equal(t, h, got.Home)
	assert.Equal(t, row.ClassChat, classOf(got, "c1"))
}

func TestReadLegacy_AFreshHomeIsEmpty(t *testing.T) {
	got, err := Read(context.Background(), fakeSources{}.sources())

	require.NoError(t, err)
	assert.Empty(t, got.Rows)
	assert.Empty(t, got.Trees)
}

func TestReadLegacy_AFailingSourceNamesItself(t *testing.T) {
	for _, name := range []string{"projects", "workspaces", "repos", "chats", "nodes", "folders"} {
		t.Run(name, func(t *testing.T) {
			_, err := Read(context.Background(), fakeSources{failAt: name}.sources())

			require.ErrorIs(t, err, errBroken)
			assert.ErrorContains(t, err, name)
		})
	}
}

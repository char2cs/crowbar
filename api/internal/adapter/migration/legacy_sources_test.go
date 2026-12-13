package migration

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

var errBroken = errors.New("broken source")

type fakeSources struct {
	home   LegacyHome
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
	[]legacyProject,
	error,
) {
	return f.home.Projects, f.fail("projects")
}

func (f fakeSources) Workspaces(
	context.Context,
) (
	[]legacyWorkspace,
	error,
) {
	return f.home.Workspaces, f.fail("workspaces")
}

func (f fakeSources) Repos(
	context.Context,
) (
	[]legacyRepository,
	error,
) {
	return f.home.Repos, f.fail("repos")
}

func (f fakeSources) Chats(
	context.Context,
) (
	[]LegacyChat,
	[]string,
	error,
) {
	return f.home.Chats, f.home.UnreadChats, f.fail("chats")
}

func (f fakeSources) Nodes(
	context.Context,
) (
	[]tree.Node,
	error,
) {
	return f.home.Nodes, f.fail("nodes")
}

func (f fakeSources) Folders(
	context.Context,
) (
	[]tree.Folder,
	error,
) {
	return f.home.Folders, f.fail("folders")
}

func (f fakeSources) sources() LegacySources {
	return LegacySources{Records: f, Placements: f, Folders: f}
}

func TestReadLegacy_ClassifiesWhatTheSourcesHold(t *testing.T) {
	h := baseHome()
	h.Chats = []LegacyChat{{ID: "c1", Workspace: "home1"}}

	got, err := ReadLegacy(context.Background(), fakeSources{home: h}.sources())

	require.NoError(t, err)
	assert.Equal(t, h, got.Home)
	assert.Equal(t, ClassChat, classOf(got, "c1"))
}

func TestReadLegacy_AFreshHomeIsEmpty(t *testing.T) {
	got, err := ReadLegacy(context.Background(), fakeSources{}.sources())

	require.NoError(t, err)
	assert.Empty(t, got.Rows)
	assert.Empty(t, got.Trees)
}

func TestReadLegacy_AFailingSourceNamesItself(t *testing.T) {
	for _, name := range []string{"projects", "workspaces", "repos", "chats", "nodes", "folders"} {
		t.Run(name, func(t *testing.T) {
			_, err := ReadLegacy(context.Background(), fakeSources{failAt: name}.sources())

			require.ErrorIs(t, err, errBroken)
			assert.ErrorContains(t, err, name)
		})
	}
}

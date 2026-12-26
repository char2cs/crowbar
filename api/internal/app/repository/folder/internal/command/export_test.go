package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

const ExtDir = "/h/spaces/space-1/git/"

const Extension = "git"

const ImportedPath = "/home/u/.crowbar/projects/p/slug/feat/worktree"

type AllowedPaths map[string]bool

func (a AllowedPaths) Allows(
	path string,
) bool {
	return a[path]
}

func ExtensionOwner(
	t *testing.T,
	name string,
) folder.Owner {
	t.Helper()
	owner, err := folder.ParseOwner(name)
	require.NoError(t, err)
	return owner
}

const TestSpace = "space-1"

const EndOfLevel = 1 << 20

const NoParent = ""

const RepoKey = "repo:/src/crowbar"

const WorktreeID = "wt-1"

func OwnedFolder(
	t *testing.T,
	id string,
	parent string,
	owner folder.Owner,
	key string,
) folder.Folder {
	t.Helper()
	made, err := folder.New(id, TestSpace, owner, key)
	require.NoError(t, err)
	made.Parent = parent
	made.Style.Label = id
	return made
}

type WorkingSet map[domainthread.ID]bool

func (w WorkingSet) IsWorking(
	thread domainthread.ID,
) bool {
	return w[thread]
}

func GapFree(
	t *testing.T,
	tree domaintree.Tree,
) {
	t.Helper()
	parents := map[string]bool{"": true}
	for _, stored := range tree.Folders() {
		parents[stored.ID] = true
	}
	for _, placed := range tree.Placements() {
		parents[placed.Parent()] = true
	}
	for parent := range parents {
		for want, row := range tree.Children(parent) {
			assert.Equal(t, want, row.Order, "level %q", parent)
		}
	}
}

func Orders(
	tree domaintree.Tree,
	parent string,
) (
	ids []string,
) {
	for _, row := range tree.Children(parent) {
		ids = append(ids, row.ID)
	}
	return ids
}

const OtherSpace = "space-2"

const GitOwner = "git"

const Shards = 8

const QueueDepth = 1000

package alloc_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func Applied(
	t *testing.T,
	cmd Step,
	current *ledger.Aggregate,
) ledger.Aggregate {
	t.Helper()
	require.NoError(t, cmd.Validate(current))
	return cmd.EmitEvent(current)
}

const TestHome = "/h"

const ExtDir = "/h/spaces/space-1/git/"

const Extension = "git"

const ImportedPath = "/home/u/.crowbar/projects/p/slug/feat/worktree"

func RefusedWith(
	t *testing.T,
	cmd Step,
	current *ledger.Aggregate,
	want problem.Code,
) {
	t.Helper()
	err := cmd.Validate(current)
	require.Error(t, err)
	assert.Equal(t, want, problem.CodeOf(err))
	if current == nil {
		assert.Empty(t, cmd.EmitEvent(nil).Allocations)
		return
	}
	assert.Equal(t, *current, cmd.EmitEvent(current))
}

type Step interface {
	Validate(current *ledger.Aggregate) error
	EmitEvent(current *ledger.Aggregate) ledger.Aggregate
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

func Seeded(
	t *testing.T,
	folders ...folder.Folder,
) ledger.Aggregate {
	t.Helper()
	tree := domaintree.Empty(TestSpace)
	for _, stored := range folders {
		var err error
		tree, err = tree.InsertFolder(stored, EndOfLevel)
		require.NoError(t, err)
	}
	return ledger.NewAggregate(TestSpace).WithTree(tree)
}

func TreeOf(
	t *testing.T,
	aggregate ledger.Aggregate,
) domaintree.Tree {
	t.Helper()
	tree, err := aggregate.Tree()
	require.NoError(t, err)
	return tree
}

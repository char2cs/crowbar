package detach_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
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

func OwnedFixture(
	t *testing.T,
) ledger.Aggregate {
	t.Helper()
	owner := ExtensionOwner(t, "git")
	repo := OwnedFolder(t, "repo", NoParent, owner, RepoKey)
	repo.Path = "/src/crowbar"
	return WithIgnore(Seeded(t, repo), "repo", "build/", "!/.git/")
}

func WithIgnore(
	aggregate ledger.Aggregate,
	id string,
	patterns ...string,
) ledger.Aggregate {
	aggregate.Ignore = map[string][]string{id: patterns}
	return aggregate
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

type WorkingSet map[domainthread.ID]bool

func (w WorkingSet) IsWorking(
	thread domainthread.ID,
) bool {
	return w[thread]
}

const WorktreeKey = "wt:/spaces/s/git/feat.1"

package owned_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	commandowner "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owner"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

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

func RemoveOf(
	t *testing.T,
	change func(*commandowner.Remove),
) (
	cmd commandowner.Remove,
) {
	t.Helper()
	cmd = commandowner.Remove{
		Space:   TestSpace,
		Owner:   ExtensionOwner(t, "git"),
		Key:     WorktreeKey,
		Removal: commandowner.Removal{Origin: origin.UserOrigin()},
		Working: WorkingSet{},
	}
	change(&cmd)
	return cmd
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

func Settle(
	t *testing.T,
	cmd commandowner.Upsert,
	current *ledger.Aggregate,
) ledger.Aggregate {
	t.Helper()
	require.NoError(t, cmd.Validate(current))
	return cmd.EmitEvent(current)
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

func UpsertOf(
	t *testing.T,
	change func(*commandowner.Upsert),
) (
	cmd commandowner.Upsert,
) {
	t.Helper()
	cmd = commandowner.Upsert{
		Space: TestSpace,
		Owner: ExtensionOwner(t, "git"),
		Key:   RepoKey,
		ID:    WorktreeID,
		Spec: commandowner.Spec{
			Path:  "/src/crowbar",
			Style: style.Style{Label: "crowbar"},
			State: folder.Ready(),
		},
		Paths: AllowedPaths{"/src/crowbar": true, "/src/other": true},
	}
	change(&cmd)
	return cmd
}

type WorkingSet map[domainthread.ID]bool

func (w WorkingSet) IsWorking(
	thread domainthread.ID,
) bool {
	return w[thread]
}

const WorktreeKey = "wt:/spaces/s/git/feat.1"

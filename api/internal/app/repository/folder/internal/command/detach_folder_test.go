package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func withIgnore(
	aggregate ledger.Aggregate,
	id string,
	patterns ...string,
) ledger.Aggregate {
	aggregate.Ignore = map[string][]string{id: patterns}
	return aggregate
}

func ownedFixture(
	t *testing.T,
) ledger.Aggregate {
	t.Helper()
	owner := extensionOwner(t, "git")
	repo := ownedFolder(t, "repo", noParent, owner, repoKey)
	repo.Path = "/src/crowbar"
	return withIgnore(seeded(t, repo), "repo", "build/", "!/.git/")
}

func TestDetach_DetachesAReadyFolderAndDropsItsPatterns(t *testing.T) {
	current := ownedFixture(t)

	got := applied(t, command.DetachFolder{Space: testSpace, ID: "repo"}, &current)

	stored, found := treeOf(t, got).Folder("repo")
	require.True(t, found)
	assert.True(t, stored.Detached)
	assert.Equal(t, uint64(2), stored.Rev)
	assert.Empty(t, got.Ignore)
}

func TestDetach_DetachingTwiceChangesNothingMore(t *testing.T) {
	current := ownedFixture(t)
	first := applied(t, command.DetachFolder{Space: testSpace, ID: "repo"}, &current)

	second := applied(t, command.DetachFolder{Space: testSpace, ID: "repo"}, &first)

	assert.Equal(t, first, second)
}

func TestDetach_ChildrenKeepTheirParent(t *testing.T) {
	owner := extensionOwner(t, "git")
	current := seeded(t,
		ownedFolder(t, "repo", noParent, owner, repoKey),
		ownedFolder(t, "wt", "repo", owner, worktreeKey),
	)

	got := applied(t, command.DetachFolder{Space: testSpace, ID: "repo"}, &current)

	child, _ := treeOf(t, got).Folder("wt")
	assert.Equal(t, "repo", child.Parent)
}

func TestDetach_Refusals(t *testing.T) {
	owner := extensionOwner(t, "git")
	busy := ownedFolder(t, "busy", noParent, owner, "k")
	busy.State = folder.Busy("op-1")
	user := ownedFolder(t, "mine", noParent, folder.UserOwner(), "")
	tests := []struct {
		name    string
		current ledger.Aggregate
		id      string
		want    problem.Code
	}{
		{"missing", seeded(t), "nope", problem.NotFound},
		{"busy", seeded(t, busy), "busy", problem.Conflict},
		{"user folder", seeded(t, user), "mine", problem.Forbidden},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			refusedWith(t, command.DetachFolder{Space: testSpace, ID: tc.id}, &tc.current, tc.want)
		})
	}
}

func TestDetach_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := command.DetachFolder{Space: testSpace, ID: "repo"}

	assert.Equal(t, testSpace, cmd.AggregateID())
	assert.Equal(t, "folder.detached."+testSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}

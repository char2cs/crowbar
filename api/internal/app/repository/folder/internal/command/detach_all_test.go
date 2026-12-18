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

func twoOwners(
	t *testing.T,
) ledger.Aggregate {
	t.Helper()
	ext := extensionOwner(t, "git")
	other := extensionOwner(t, "flow")
	current := seeded(t,
		ownedFolder(t, "repo", noParent, ext, repoKey),
		ownedFolder(t, "wt", "repo", ext, worktreeKey),
		ownedFolder(t, "theirs", noParent, other, "theirs"),
		ownedFolder(t, "mine", noParent, folder.UserOwner(), ""),
	)
	current.Ignore = map[string][]string{"repo": {"a"}, "wt": {"b"}, "theirs": {"c"}}
	return current
}

func TestDetachAllOf_DetachesOnlyTheOwnersFoldersAndDropsTheirPatterns(t *testing.T) {
	current := twoOwners(t)

	got := applied(t, command.DetachAll{Space: testSpace, Owner: extensionOwner(t, "git")}, &current)

	tree := treeOf(t, got)
	detached := map[string]bool{}
	for _, stored := range tree.Folders() {
		detached[stored.ID] = stored.Detached
	}
	assert.Equal(t, map[string]bool{"repo": true, "wt": true, "theirs": false, "mine": false}, detached)
	assert.Equal(t, map[string][]string{"theirs": {"c"}}, got.Ignore)
}

func TestDetachAllOf_RunningAgainChangesNothing(t *testing.T) {
	current := twoOwners(t)
	cmd := command.DetachAll{Space: testSpace, Owner: extensionOwner(t, "git")}
	first := applied(t, cmd, &current)

	second := applied(t, cmd, &first)

	assert.Equal(t, first, second)
}

func TestDetachAllOf_TheUserOwnsNothingToDetach(t *testing.T) {
	current := twoOwners(t)

	refusedWith(t, command.DetachAll{Space: testSpace, Owner: folder.UserOwner()}, &current, problem.Forbidden)
}

func TestDetachAllOf_AnAggregateThatNeverExistedHoldsNothing(t *testing.T) {
	got := applied(t, command.DetachAll{Space: testSpace, Owner: extensionOwner(t, "git")}, nil)

	require.Empty(t, got.Folders)
}

func TestDetachAllOf_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := command.DetachAll{Space: testSpace}

	assert.Equal(t, testSpace, cmd.AggregateID())
	assert.Equal(t, "folder.detached-all."+testSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}

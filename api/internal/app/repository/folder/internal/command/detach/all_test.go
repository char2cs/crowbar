package detach_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/detach"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func twoOwners(
	t *testing.T,
) ledger.Aggregate {
	t.Helper()
	ext := ExtensionOwner(t, "git")
	other := ExtensionOwner(t, "flow")
	current := Seeded(t,
		OwnedFolder(t, "repo", NoParent, ext, RepoKey),
		OwnedFolder(t, "wt", "repo", ext, WorktreeKey),
		OwnedFolder(t, "theirs", NoParent, other, "theirs"),
		OwnedFolder(t, "mine", NoParent, folder.UserOwner(), ""),
	)
	current.Ignore = map[string][]string{"repo": {"a"}, "wt": {"b"}, "theirs": {"c"}}
	return current
}

func TestDetachAllOf_DetachesOnlyTheOwnersFoldersAndDropsTheirPatterns(t *testing.T) {
	current := twoOwners(t)

	got := Applied(t, detach.All{Space: TestSpace, Owner: ExtensionOwner(t, "git")}, &current)

	tree := TreeOf(t, got)
	detached := map[string]bool{}
	for _, stored := range tree.Folders() {
		detached[stored.ID] = stored.Detached
	}
	assert.Equal(t, map[string]bool{"repo": true, "wt": true, "theirs": false, "mine": false}, detached)
	assert.Equal(t, map[string][]string{"theirs": {"c"}}, got.Ignore)
}

func TestDetachAllOf_RunningAgainChangesNothing(t *testing.T) {
	current := twoOwners(t)
	cmd := detach.All{Space: TestSpace, Owner: ExtensionOwner(t, "git")}
	first := Applied(t, cmd, &current)

	second := Applied(t, cmd, &first)

	assert.Equal(t, first, second)
}

func TestDetachAllOf_TheUserOwnsNothingToDetach(t *testing.T) {
	current := twoOwners(t)

	RefusedWith(t, detach.All{Space: TestSpace, Owner: folder.UserOwner()}, &current, problem.Forbidden)
}

func TestDetachAllOf_AnAggregateThatNeverExistedHoldsNothing(t *testing.T) {
	got := Applied(t, detach.All{Space: TestSpace, Owner: ExtensionOwner(t, "git")}, nil)

	require.Empty(t, got.Folders)
}

func TestDetachAllOf_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := detach.All{Space: TestSpace}

	assert.Equal(t, TestSpace, cmd.AggregateID())
	assert.Equal(t, "folder.detached-all."+TestSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}

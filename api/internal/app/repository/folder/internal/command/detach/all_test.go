package detach_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/detach"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func twoOwners(
	t *testing.T,
) ledger.Aggregate {
	t.Helper()
	ext := spy.ExtensionOwner(t, "git")
	other := spy.ExtensionOwner(t, "flow")
	current := spy.Seeded(t,
		spy.OwnedFolder(t, "repo", spy.NoParent, ext, spy.RepoKey),
		spy.OwnedFolder(t, "wt", "repo", ext, spy.WorktreeKey),
		spy.OwnedFolder(t, "theirs", spy.NoParent, other, "theirs"),
		spy.OwnedFolder(t, "mine", spy.NoParent, folder.UserOwner(), ""),
	)
	current.Ignore = map[string][]string{"repo": {"a"}, "wt": {"b"}, "theirs": {"c"}}
	return current
}

func TestDetachAllOf_DetachesOnlyTheOwnersFoldersAndDropsTheirPatterns(t *testing.T) {
	current := twoOwners(t)

	got := spy.Applied(t, detach.DetachAll{Space: spy.TestSpace, Owner: spy.ExtensionOwner(t, "git")}, &current)

	tree := spy.TreeOf(t, got)
	detached := map[string]bool{}
	for _, stored := range tree.Folders() {
		detached[stored.ID] = stored.Detached
	}
	assert.Equal(t, map[string]bool{"repo": true, "wt": true, "theirs": false, "mine": false}, detached)
	assert.Equal(t, map[string][]string{"theirs": {"c"}}, got.Ignore)
}

func TestDetachAllOf_RunningAgainChangesNothing(t *testing.T) {
	current := twoOwners(t)
	cmd := detach.DetachAll{Space: spy.TestSpace, Owner: spy.ExtensionOwner(t, "git")}
	first := spy.Applied(t, cmd, &current)

	second := spy.Applied(t, cmd, &first)

	assert.Equal(t, first, second)
}

func TestDetachAllOf_TheUserOwnsNothingToDetach(t *testing.T) {
	current := twoOwners(t)

	spy.RefusedWith(t, detach.DetachAll{Space: spy.TestSpace, Owner: folder.UserOwner()}, &current, problem.Forbidden)
}

func TestDetachAllOf_AnAggregateThatNeverExistedHoldsNothing(t *testing.T) {
	got := spy.Applied(t, detach.DetachAll{Space: spy.TestSpace, Owner: spy.ExtensionOwner(t, "git")}, nil)

	require.Empty(t, got.Folders)
}

func TestDetachAllOf_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := detach.DetachAll{Space: spy.TestSpace}

	assert.Equal(t, spy.TestSpace, cmd.AggregateID())
	assert.Equal(t, "folder.detached-all."+spy.TestSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}

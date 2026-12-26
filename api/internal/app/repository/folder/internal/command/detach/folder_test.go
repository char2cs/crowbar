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

func TestDetach_DetachesAReadyFolderAndDropsItsPatterns(t *testing.T) {
	current := OwnedFixture(t)

	got := Applied(t, detach.Folder{Space: TestSpace, ID: "repo"}, &current)

	stored, found := TreeOf(t, got).Folder("repo")
	require.True(t, found)
	assert.True(t, stored.Detached)
	assert.Equal(t, uint64(2), stored.Rev)
	assert.Empty(t, got.Ignore)
}

func TestDetach_DetachingTwiceChangesNothingMore(t *testing.T) {
	current := OwnedFixture(t)
	first := Applied(t, detach.Folder{Space: TestSpace, ID: "repo"}, &current)

	second := Applied(t, detach.Folder{Space: TestSpace, ID: "repo"}, &first)

	assert.Equal(t, first, second)
}

func TestDetach_ChildrenKeepTheirParent(t *testing.T) {
	owner := ExtensionOwner(t, "git")
	current := Seeded(t,
		OwnedFolder(t, "repo", NoParent, owner, RepoKey),
		OwnedFolder(t, "wt", "repo", owner, WorktreeKey),
	)

	got := Applied(t, detach.Folder{Space: TestSpace, ID: "repo"}, &current)

	child, _ := TreeOf(t, got).Folder("wt")
	assert.Equal(t, "repo", child.Parent)
}

func TestDetach_Refusals(t *testing.T) {
	owner := ExtensionOwner(t, "git")
	busy := OwnedFolder(t, "busy", NoParent, owner, "k")
	busy.State = folder.Busy("op-1")
	user := OwnedFolder(t, "mine", NoParent, folder.UserOwner(), "")
	tests := []struct {
		name    string
		current ledger.Aggregate
		id      string
		want    problem.Code
	}{
		{"missing", Seeded(t), "nope", problem.NotFound},
		{"busy", Seeded(t, busy), "busy", problem.Conflict},
		{"user folder", Seeded(t, user), "mine", problem.Forbidden},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			RefusedWith(t, detach.Folder{Space: TestSpace, ID: tc.id}, &tc.current, tc.want)
		})
	}
}

func TestDetach_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := detach.Folder{Space: TestSpace, ID: "repo"}

	assert.Equal(t, TestSpace, cmd.AggregateID())
	assert.Equal(t, "folder.detached."+TestSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}

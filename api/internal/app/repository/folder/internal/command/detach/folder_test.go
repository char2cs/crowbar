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

func TestDetach_DetachesAReadyFolderAndDropsItsPatterns(t *testing.T) {
	current := spy.OwnedFixture(t)

	got := spy.Applied(t, detach.DetachFolder{Space: spy.TestSpace, ID: "repo"}, &current)

	stored, found := spy.TreeOf(t, got).Folder("repo")
	require.True(t, found)
	assert.True(t, stored.Detached)
	assert.Equal(t, uint64(2), stored.Rev)
	assert.Empty(t, got.Ignore)
}

func TestDetach_DetachingTwiceChangesNothingMore(t *testing.T) {
	current := spy.OwnedFixture(t)
	first := spy.Applied(t, detach.DetachFolder{Space: spy.TestSpace, ID: "repo"}, &current)

	second := spy.Applied(t, detach.DetachFolder{Space: spy.TestSpace, ID: "repo"}, &first)

	assert.Equal(t, first, second)
}

func TestDetach_ChildrenKeepTheirParent(t *testing.T) {
	owner := spy.ExtensionOwner(t, "git")
	current := spy.Seeded(t,
		spy.OwnedFolder(t, "repo", spy.NoParent, owner, spy.RepoKey),
		spy.OwnedFolder(t, "wt", "repo", owner, spy.WorktreeKey),
	)

	got := spy.Applied(t, detach.DetachFolder{Space: spy.TestSpace, ID: "repo"}, &current)

	child, _ := spy.TreeOf(t, got).Folder("wt")
	assert.Equal(t, "repo", child.Parent)
}

func TestDetach_Refusals(t *testing.T) {
	owner := spy.ExtensionOwner(t, "git")
	busy := spy.OwnedFolder(t, "busy", spy.NoParent, owner, "k")
	busy.State = folder.Busy("op-1")
	user := spy.OwnedFolder(t, "mine", spy.NoParent, folder.UserOwner(), "")
	tests := []struct {
		name    string
		current ledger.Aggregate
		id      string
		want    problem.Code
	}{
		{"missing", spy.Seeded(t), "nope", problem.NotFound},
		{"busy", spy.Seeded(t, busy), "busy", problem.Conflict},
		{"user folder", spy.Seeded(t, user), "mine", problem.Forbidden},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			spy.RefusedWith(t, detach.DetachFolder{Space: spy.TestSpace, ID: tc.id}, &tc.current, tc.want)
		})
	}
}

func TestDetach_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := detach.DetachFolder{Space: spy.TestSpace, ID: "repo"}

	assert.Equal(t, spy.TestSpace, cmd.AggregateID())
	assert.Equal(t, "folder.detached."+spy.TestSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}

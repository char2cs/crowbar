package detach_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/detach"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestReattach_DrawsTheSameKeyAgainWithItsChildrenInside(t *testing.T) {
	current := twoOwners(t)
	owner := ExtensionOwner(t, "git")
	detached := Applied(t, detach.All{Space: TestSpace, Owner: owner}, &current)

	got := Applied(t, detach.Reattach{Space: TestSpace, Owner: owner, Key: RepoKey}, &detached)

	tree := TreeOf(t, got)
	repo, _ := tree.Folder("repo")
	child, _ := tree.Folder("wt")
	assert.False(t, repo.Detached)
	assert.True(t, child.Detached)
	assert.Equal(t, "repo", child.Parent)
}

func TestReattach_AFolderThatIsDrawnChangesNothing(t *testing.T) {
	current := twoOwners(t)

	got := Applied(t, detach.Reattach{Space: TestSpace, Owner: ExtensionOwner(t, "git"), Key: RepoKey}, &current)

	assert.Equal(t, current, got)
}

func TestReattach_Refusals(t *testing.T) {
	current := twoOwners(t)
	tests := []struct {
		name  string
		owner folder.Owner
		key   string
		want  problem.Code
	}{
		{"unknown key", ExtensionOwner(t, "git"), "repo:/none", problem.NotFound},
		{"another owner's key", ExtensionOwner(t, "flow"), RepoKey, problem.NotFound},
		{"the user", folder.UserOwner(), RepoKey, problem.Forbidden},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			RefusedWith(t, detach.Reattach{Space: TestSpace, Owner: tc.owner, Key: tc.key}, &current, tc.want)
		})
	}
}

func TestReattach_AnUnreadableAggregateIsRefused(t *testing.T) {
	broken := twoOwners(t)
	broken.Folders[0].Owner = "Not Valid"

	require.Error(t, detach.Reattach{Space: TestSpace, Owner: ExtensionOwner(t, "git"), Key: RepoKey}.Validate(&broken))
}

func TestReattach_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := detach.Reattach{Space: TestSpace}

	assert.Equal(t, TestSpace, cmd.AggregateID())
	assert.Equal(t, "folder.reattached."+TestSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}

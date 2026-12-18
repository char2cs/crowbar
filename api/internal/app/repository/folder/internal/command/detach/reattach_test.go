package detach_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/detach"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestReattach_DrawsTheSameKeyAgainWithItsChildrenInside(t *testing.T) {
	current := twoOwners(t)
	owner := spy.ExtensionOwner(t, "git")
	detached := spy.Applied(t, detach.DetachAll{Space: spy.TestSpace, Owner: owner}, &current)

	got := spy.Applied(t, detach.DetachReattach{Space: spy.TestSpace, Owner: owner, Key: spy.RepoKey}, &detached)

	tree := spy.TreeOf(t, got)
	repo, _ := tree.Folder("repo")
	child, _ := tree.Folder("wt")
	assert.False(t, repo.Detached)
	assert.True(t, child.Detached)
	assert.Equal(t, "repo", child.Parent)
}

func TestReattach_AFolderThatIsDrawnChangesNothing(t *testing.T) {
	current := twoOwners(t)

	got := spy.Applied(t, detach.DetachReattach{Space: spy.TestSpace, Owner: spy.ExtensionOwner(t, "git"), Key: spy.RepoKey}, &current)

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
		{"unknown key", spy.ExtensionOwner(t, "git"), "repo:/none", problem.NotFound},
		{"another owner's key", spy.ExtensionOwner(t, "flow"), spy.RepoKey, problem.NotFound},
		{"the user", folder.UserOwner(), spy.RepoKey, problem.Forbidden},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			spy.RefusedWith(t, detach.DetachReattach{Space: spy.TestSpace, Owner: tc.owner, Key: tc.key}, &current, tc.want)
		})
	}
}

func TestReattach_AnUnreadableAggregateIsRefused(t *testing.T) {
	broken := twoOwners(t)
	broken.Folders[0].Owner = "Not Valid"

	require.Error(t, detach.DetachReattach{Space: spy.TestSpace, Owner: spy.ExtensionOwner(t, "git"), Key: spy.RepoKey}.Validate(&broken))
}

func TestReattach_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := detach.DetachReattach{Space: spy.TestSpace}

	assert.Equal(t, spy.TestSpace, cmd.AggregateID())
	assert.Equal(t, "folder.reattached."+spy.TestSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}

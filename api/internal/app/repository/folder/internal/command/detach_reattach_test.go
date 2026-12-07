package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestReattach_DrawsTheSameKeyAgainWithItsChildrenInside(t *testing.T) {
	current := twoOwners(t)
	owner := extensionOwner(t, "git")
	detached := applied(t, command.DetachAll{Space: testSpace, Owner: owner}, &current)

	got := applied(t, command.DetachReattach{Space: testSpace, Owner: owner, Key: repoKey}, &detached)

	tree := treeOf(t, got)
	repo, _ := tree.Folder("repo")
	child, _ := tree.Folder("wt")
	assert.False(t, repo.Detached)
	assert.True(t, child.Detached)
	assert.Equal(t, "repo", child.Parent)
}

func TestReattach_AFolderThatIsDrawnChangesNothing(t *testing.T) {
	current := twoOwners(t)

	got := applied(t, command.DetachReattach{Space: testSpace, Owner: extensionOwner(t, "git"), Key: repoKey}, &current)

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
		{"unknown key", extensionOwner(t, "git"), "repo:/none", problem.NotFound},
		{"another owner's key", extensionOwner(t, "flow"), repoKey, problem.NotFound},
		{"the user", folder.UserOwner(), repoKey, problem.Forbidden},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			refusedWith(t, command.DetachReattach{Space: testSpace, Owner: tc.owner, Key: tc.key}, &current, tc.want)
		})
	}
}

func TestReattach_AnUnreadableAggregateIsRefused(t *testing.T) {
	broken := twoOwners(t)
	broken.Folders[0].Owner = "Not Valid"

	require.Error(t, command.DetachReattach{Space: testSpace, Owner: extensionOwner(t, "git"), Key: repoKey}.Validate(&broken))
}

func TestReattach_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := command.DetachReattach{Space: testSpace}

	assert.Equal(t, testSpace, cmd.AggregateID())
	assert.Equal(t, "folder.reattached."+testSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}

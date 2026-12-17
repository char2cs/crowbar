package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func actionByID(
	t *testing.T,
	id string,
) contribution.Action {
	t.Helper()
	got, _ := read(t)
	for _, item := range got.Entry.Contributions.Actions {
		if item.ID == id {
			return item
		}
	}
	require.Failf(t, "action not found", "%s", id)
	return contribution.Action{}
}

func TestAction_Confirm(t *testing.T) {
	got := actionByID(t, "git.detach")

	assert.Equal(t, "row", got.Surface)
	assert.Equal(t, "hover", got.Placement)
	assert.Equal(t, "link-break", got.Icon)
	assert.Equal(t, "stated", got.On)
	require.NotNil(t, got.Confirm)
	assert.Equal(t, "Detach to manage {branch}", got.Confirm.Title)
	assert.Equal(t, "Detach", got.Confirm.ConfirmLabel)
	assert.False(t, got.Confirm.Destructive)
	assert.Nil(t, got.Input)
	assert.Nil(t, got.Opens)
}

func TestAction_DirectoryInput(t *testing.T) {
	got := actionByID(t, "git.add-repo")

	assert.Equal(t, &contribution.DirectoryInput{Title: "Add repository", Submit: "Add repository"}, got.Input)
	assert.Equal(t, "before:new-folder", got.Order)
	assert.Equal(t, "space", got.Surface)
}

func TestAction_Flags(t *testing.T) {
	assert.True(t, actionByID(t, "git.retry").Retry)
	assert.True(t, actionByID(t, "git.discard").Hold)
	assert.False(t, actionByID(t, "git.lock").Hold)
}

package registry_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type folderActionsCase struct {
	name     string
	disabled bool
	owner    domain.ExtensionID
	rename   string
	icon     string
	retry    string
	declared bool
}

func TestFolderActions(t *testing.T) {
	tests := []folderActionsCase{
		{name: "the actions an enabled owner declares", owner: gitID, rename: "git.rename", icon: "git.change-icon", retry: "git.retry", declared: true},
		{name: "a disabled owner", disabled: true, owner: gitID},
		{name: "an unknown owner", owner: "other"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c folderActionsCase) check(t *testing.T) {
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	if c.disabled {
		require.NoError(t, e.registry.Disable(context.Background(), gitID))
	}

	rename, renames := e.registry.RenameAction(c.owner)
	icon, icons := e.registry.IconAction(c.owner)
	retry, retries := e.registry.RetryAction(c.owner)

	assert.Equal(t, []string{c.rename, c.icon, c.retry}, []string{rename, icon, retry})
	assert.Equal(t, []bool{c.declared, c.declared, c.declared}, []bool{renames, icons, retries})
}

type heldActionCase struct {
	name     string
	disabled bool
	owner    domain.ExtensionID
	action   string
	want     bool
}

func TestHeldAction(t *testing.T) {
	tests := []heldActionCase{
		{name: "a hold action", owner: gitID, action: "git.discard", want: true},
		{name: "the on-close action of an opening action", owner: gitID, action: "git.discard-done", want: true},
		{name: "a plain action", owner: gitID, action: "git.detach"},
		{name: "an unknown action", owner: gitID, action: "git.nothing"},
		{name: "a disabled extension", disabled: true, owner: gitID, action: "git.discard"},
		{name: "an unknown owner", owner: "other", action: "git.discard"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c heldActionCase) check(t *testing.T) {
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	if c.disabled {
		require.NoError(t, e.registry.Disable(context.Background(), gitID))
	}

	assert.Equal(t, c.want, e.registry.HeldAction(c.owner, c.action))
}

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

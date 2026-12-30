package owner_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	commandowner "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owner"
	"github.com/char2cs/crowbar/api/internal/domain/folder/option"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func optionsOf(
	t *testing.T,
	key string,
) commandowner.SetOptions {
	t.Helper()
	return commandowner.SetOptions{
		Space:   TestSpace,
		Owner:   ExtensionOwner(t, "git"),
		Key:     key,
		Options: option.Options{Fixed: true, Attention: option.AttentionFailed},
	}
}

func TestSetOptions_StoresThemOnTheOwnersRow(t *testing.T) {
	current := Seeded(t, OwnedFolder(t, "repo", NoParent, ExtensionOwner(t, "git"), RepoKey))
	cmd := optionsOf(t, RepoKey)

	require.NoError(t, cmd.Validate(&current))
	got := cmd.EmitEvent(&current)

	row, _ := TreeOf(t, got).Folder("repo")
	assert.Equal(t, cmd.Options, row.Options)
}

func TestSetOptions_Refused(t *testing.T) {
	tests := []struct {
		name string
		key  string
		code problem.Code
	}{
		{"an unknown key", "nowhere", problem.NotFound},
		{"a key of another owner", "mine", problem.NotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			current := Seeded(t, OwnedFolder(t, "other", NoParent, ExtensionOwner(t, "flow"), "mine"))
			cmd := optionsOf(t, tc.key)

			err := cmd.Validate(&current)

			assert.Equal(t, tc.code, problem.CodeOf(err))
			assert.Equal(t, current, cmd.EmitEvent(&current))
		})
	}
}

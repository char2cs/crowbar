package folder_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestParseOwner(t *testing.T) {
	tests := []struct {
		name     string
		raw      string
		wantUser bool
	}{
		{"user", "user", true},
		{"extension", "git", false},
		{"extension with digits and hyphens", "flow-2", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := folder.ParseOwner(tc.raw)
			require.NoError(t, err)
			assert.Equal(t, tc.wantUser, got.IsUser())
			assert.Equal(t, tc.raw, got.String())
		})
	}
}

func TestParseOwner_Invalid(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{"empty", ""},
		{"uppercase", "Git"},
		{"leading digit", "1git"},
		{"space", "my ext"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := folder.ParseOwner(tc.raw)
			require.Error(t, err)
			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
		})
	}
}

func TestOwner_ConstructorsAgreeWithParse(t *testing.T) {
	parsed, err := folder.ParseOwner("git")
	require.NoError(t, err)

	assert.Equal(t, folder.ExtensionOwner(extension.ID("git")), parsed)
	user, err := folder.ParseOwner("user")
	require.NoError(t, err)
	assert.Equal(t, folder.UserOwner(), user)
	assert.NotEqual(t, folder.UserOwner(), parsed)
}

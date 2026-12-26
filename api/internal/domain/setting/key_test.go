package setting_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
)

func TestParseKey(t *testing.T) {
	tests := []struct {
		name   string
		raw    string
		prefix string
	}{
		{"extension key", "git.compactGitStatusBadges", "git"},
		{"core key", "core.theme", "core"},
		{"dotted name", "my-ext.a.b", "my-ext"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := setting.ParseKey(tc.raw)
			require.NoError(t, err)
			assert.Equal(t, tc.raw, got.String())
			assert.Equal(t, tc.prefix, got.Prefix())
		})
	}
}

func TestParseKey_Invalid(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{"empty", ""},
		{"no separator", "git"},
		{"empty name", "git."},
		{"empty prefix", ".x"},
		{"uppercase prefix", "Git.x"},
		{"digit prefix", "2git.x"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := setting.ParseKey(tc.raw)
			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
		})
	}
}

func TestKeyOwnedBy(t *testing.T) {
	key, err := setting.ParseKey("git.showGitStatusInFileTree")
	require.NoError(t, err)
	tests := []struct {
		name string
		id   extension.ID
		want bool
	}{
		{"owner", "git", true},
		{"other", "git2", false},
		{"core", "core", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, key.OwnedBy(tc.id))
		})
	}
}

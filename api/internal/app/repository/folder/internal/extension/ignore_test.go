package extension_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/extension"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	extensionfolder "github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
)

var _ extensionfolder.IgnoreSetter = (*extension.Ignore)(nil)

func TestExtensionIgnore_SetIgnorePatterns(t *testing.T) {
	tests := []struct {
		name     string
		patterns []string
		want     map[string][]string
	}{
		{"patterns of an owned folder", []string{"build/"}, map[string][]string{"repo": {"build/"}}},
		{"an empty list clears them", nil, map[string][]string{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			repo := Seeded(t, Roots{})

			err := repo.Extension.Ignore.SetIgnorePatterns(ctx, Extension, Space, RepoKey, tc.patterns)

			require.NoError(t, err)
			got, err := repo.IgnorePatterns(ctx, Space)
			require.NoError(t, err)
			assert.Len(t, got, len(tc.want))
			assert.Equal(t, tc.want["repo"], got["repo"])
		})
	}
}

func TestExtensionIgnore_SetIgnorePatternsNeedsAFolderTheOwnerHolds(t *testing.T) {
	tests := []struct {
		name  string
		owner domainextension.ID
		key   domainfolder.Key
	}{
		{"a key the owner does not hold", Extension, "ghost"},
		{"a folder of another extension", "flow", RepoKey},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := Seeded(t, Roots{})

			err := repo.Extension.Ignore.SetIgnorePatterns(context.Background(), tc.owner, Space, tc.key, []string{"x"})

			require.ErrorIs(t, err, folder.ErrUnknownFolder)
		})
	}
}

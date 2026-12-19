package folder_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	extensionport "github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

var _ extensionport.IgnoreSetter = (*folder.ExtensionIgnore)(nil)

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
			repo := seeded(t)

			err := folder.NewExtensionIgnore(repo).SetIgnorePatterns(ctx, extensionName, space, repoKey, tc.patterns)

			require.NoError(t, err)
			got, err := repo.IgnorePatterns(ctx, space)
			require.NoError(t, err)
			assert.Len(t, got, len(tc.want))
			assert.Equal(t, tc.want["repo"], got["repo"])
		})
	}
}

func TestExtensionIgnore_SetIgnorePatternsNeedsAFolderTheOwnerHolds(t *testing.T) {
	tests := []struct {
		name  string
		owner extension.ID
		key   domainfolder.Key
	}{
		{"a key the owner does not hold", extensionName, "ghost"},
		{"a folder of another extension", "flow", repoKey},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := seeded(t)

			err := folder.NewExtensionIgnore(repo).SetIgnorePatterns(context.Background(), tc.owner, space, tc.key, []string{"x"})

			require.ErrorIs(t, err, folder.ErrUnknownFolder)
		})
	}
}

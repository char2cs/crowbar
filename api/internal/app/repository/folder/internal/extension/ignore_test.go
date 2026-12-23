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

func TestExtensionIgnore_UnchangedPatternsWriteNothing(t *testing.T) {
	tests := []struct {
		name   string
		first  []string
		second []string
		writes int64
	}{
		{"the same patterns", []string{"build/", "dist/"}, []string{"build/", "dist/"}, 0},
		{"none twice", nil, []string{}, 0},
		{"another order", []string{"build/", "dist/"}, []string{"dist/", "build/"}, 1},
		{"one more", []string{"build/"}, []string{"build/", "dist/"}, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			repo := Seeded(t, Roots{})
			require.NoError(t, repo.Extension.Ignore.SetIgnorePatterns(ctx, Extension, Space, RepoKey, tc.first))
			before := revision(t, repo)

			require.NoError(t, repo.Extension.Ignore.SetIgnorePatterns(ctx, Extension, Space, RepoKey, tc.second))

			assert.Equal(t, before+tc.writes, revision(t, repo))
		})
	}
}

func revision(
	t *testing.T,
	repo *folder.Repository,
) int64 {
	t.Helper()
	snapshot, err := repo.Tree(context.Background(), Space)
	require.NoError(t, err)
	return snapshot.Rev
}

package folder_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	extensionport "github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

var (
	_ extensionport.FolderLister = (*folder.ExtensionFolders)(nil)
	_ extensionport.FolderWriter = (*folder.ExtensionFolders)(nil)
)

const (
	worktreePath = "/src/crowbar-wt"
	missingPath  = "/nowhere/at/all"
	repoKey      = "repo-key"
)

func gone(
	_ *testing.T,
) string {
	return missingPath
}

func keysOf(
	listed []domainfolder.Folder,
) (
	keys []string,
) {
	for _, stored := range listed {
		keys = append(keys, stored.OwnerKey)
	}
	return keys
}

func TestExtensionFolders_List(t *testing.T) {
	tests := []struct {
		name  string
		owner extension.ID
		space string
		want  []string
	}{
		{"the owner's folders", extensionName, space, []string{repoKey}},
		{"another extension", "flow", space, nil},
		{"another space", extensionName, other, nil},
	}
	folders := folder.NewExtensionFolders(seeded(t))
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			listed, err := folders.List(context.Background(), tc.owner, tc.space)

			require.NoError(t, err)
			assert.Equal(t, tc.want, keysOf(listed))
		})
	}
}

func TestExtensionFolders_Upsert(t *testing.T) {
	tests := []struct {
		name       string
		spec       owned.Spec
		wantParent string
	}{
		{
			name: "a new root folder",
			spec: owned.Spec{SpaceID: space, Key: "wt", Path: worktreePath, State: domainfolder.Ready()},
		},
		{
			name:       "a new folder under an owned one",
			spec:       owned.Spec{SpaceID: space, Key: "wt", Parent: repoKey, Path: worktreePath, State: domainfolder.Ready()},
			wantParent: "repo",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			folders := folder.NewExtensionFolders(seeded(t))

			written, err := folders.Upsert(context.Background(), extensionName, tc.spec, 0)

			require.NoError(t, err)
			assert.Equal(t, string(tc.spec.Key), written.OwnerKey)
			assert.Equal(t, tc.wantParent, written.Parent)
			assert.NotEmpty(t, written.ID)
		})
	}
}

func TestExtensionFolders_UpsertKeepsTheIdentityOfAnExistingFolder(t *testing.T) {
	folders := folder.NewExtensionFolders(seeded(t))
	spec := owned.Spec{SpaceID: space, Key: repoKey, Path: repoPath, State: domainfolder.Ready()}

	written, err := folders.Upsert(context.Background(), extensionName, spec, 0)

	require.NoError(t, err)
	assert.Equal(t, "repo", written.ID)
}

func TestExtensionFolders_UpsertRefusesAParentTheOwnerDoesNotHold(t *testing.T) {
	folders := folder.NewExtensionFolders(seeded(t))
	spec := owned.Spec{SpaceID: space, Key: "wt", Parent: "ghost", Path: worktreePath}

	_, err := folders.Upsert(context.Background(), extensionName, spec, 0)

	require.ErrorIs(t, err, folder.ErrUnknownParent)
}

func TestExtensionFolders_UpsertChecksTheExpectedRevision(t *testing.T) {
	tests := []struct {
		name    string
		rev     uint64
		wantErr assert.ErrorAssertionFunc
	}{
		{"the current revision", 1, assert.NoError},
		{"a stale revision", 99, assert.Error},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			folders := folder.NewExtensionFolders(seeded(t))
			spec := owned.Spec{SpaceID: space, Key: repoKey, Path: repoPath, State: domainfolder.Failed("boom")}

			_, err := folders.Upsert(context.Background(), extensionName, spec, tc.rev)

			tc.wantErr(t, err)
		})
	}
}

func TestExtensionFolders_Remove(t *testing.T) {
	tests := []struct {
		name  string
		key   domainfolder.Key
		path  func(t *testing.T) string
		wantK []string
	}{
		{"a folder whose path is gone", "wt", gone, []string{repoKey}},
		{"a folder whose path still exists", "wt", (*testing.T).TempDir, []string{repoKey}},
		{"a key the owner does not hold", "ghost", gone, []string{repoKey, "wt"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			folders := folder.NewExtensionFolders(seeded(t))
			spec := owned.Spec{SpaceID: space, Key: "wt", Path: tc.path(t), State: domainfolder.Ready()}
			_, err := folders.Upsert(ctx, extensionName, spec, 0)
			require.NoError(t, err)

			err = folders.Remove(ctx, extensionName, space, tc.key)

			require.NoError(t, err)
			listed, err := folders.List(ctx, extensionName, space)
			require.NoError(t, err)
			assert.ElementsMatch(t, tc.wantK, keysOf(listed))
		})
	}
}

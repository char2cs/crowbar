package extension_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/extension"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/fixture"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainowned "github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	extensionfolder "github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
)

var (
	_ extensionfolder.Lister = (*extension.Folders)(nil)
	_ extensionfolder.Writer = (*extension.Folders)(nil)
)

const (
	worktreePath = "/src/crowbar-wt"
	missingPath  = "/nowhere/at/all"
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
		owner domainextension.ID
		space string
		want  []string
	}{
		{"the owner's folders", fixture.Extension, fixture.Space, []string{fixture.RepoKey}},
		{"another extension", "flow", fixture.Space, nil},
		{"another space", fixture.Extension, fixture.Other, nil},
	}
	folders := extension.NewFolders(fixture.Seeded(t))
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
		spec       domainowned.Spec
		wantParent string
	}{
		{
			name: "a new root folder",
			spec: domainowned.Spec{SpaceID: fixture.Space, Key: "wt", Path: worktreePath, State: domainfolder.Ready()},
		},
		{
			name:       "a new folder under an owned one",
			spec:       domainowned.Spec{SpaceID: fixture.Space, Key: "wt", Parent: fixture.RepoKey, Path: worktreePath, State: domainfolder.Ready()},
			wantParent: "repo",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			folders := extension.NewFolders(fixture.Seeded(t))

			written, err := folders.Upsert(context.Background(), fixture.Extension, tc.spec, 0)

			require.NoError(t, err)
			assert.Equal(t, string(tc.spec.Key), written.OwnerKey)
			assert.Equal(t, tc.wantParent, written.Parent)
			assert.NotEmpty(t, written.ID)
		})
	}
}

func TestExtensionFolders_UpsertKeepsTheIdentityOfAnExistingFolder(t *testing.T) {
	folders := extension.NewFolders(fixture.Seeded(t))
	spec := domainowned.Spec{SpaceID: fixture.Space, Key: fixture.RepoKey, Path: fixture.RepoPath, State: domainfolder.Ready()}

	written, err := folders.Upsert(context.Background(), fixture.Extension, spec, 0)

	require.NoError(t, err)
	assert.Equal(t, "repo", written.ID)
}

func TestExtensionFolders_UpsertRefusesAParentTheOwnerDoesNotHold(t *testing.T) {
	folders := extension.NewFolders(fixture.Seeded(t))
	spec := domainowned.Spec{SpaceID: fixture.Space, Key: "wt", Parent: "ghost", Path: worktreePath}

	_, err := folders.Upsert(context.Background(), fixture.Extension, spec, 0)

	require.ErrorIs(t, err, extension.ErrUnknownParent)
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
			folders := extension.NewFolders(fixture.Seeded(t))
			spec := domainowned.Spec{SpaceID: fixture.Space, Key: fixture.RepoKey, Path: fixture.RepoPath, State: domainfolder.Failed("boom")}

			_, err := folders.Upsert(context.Background(), fixture.Extension, spec, tc.rev)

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
		{"a folder whose path is gone", "wt", gone, []string{fixture.RepoKey}},
		{"a folder whose path still exists", "wt", (*testing.T).TempDir, []string{fixture.RepoKey}},
		{"a key the owner does not hold", "ghost", gone, []string{fixture.RepoKey, "wt"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			folders := extension.NewFolders(fixture.Seeded(t))
			spec := domainowned.Spec{SpaceID: fixture.Space, Key: "wt", Path: tc.path(t), State: domainfolder.Ready()}
			_, err := folders.Upsert(ctx, fixture.Extension, spec, 0)
			require.NoError(t, err)

			err = folders.Remove(ctx, fixture.Extension, fixture.Space, tc.key)

			require.NoError(t, err)
			listed, err := folders.List(ctx, fixture.Extension, fixture.Space)
			require.NoError(t, err)
			assert.ElementsMatch(t, tc.wantK, keysOf(listed))
		})
	}
}

func TestGranted_PathsTheExtensionEngineAdmittedAreNotCheckedAgain(t *testing.T) {
	tests := []struct {
		name string
		path string
	}{
		{"a path under the space", fixture.RepoPath},
		{"a path elsewhere", "/granted/elsewhere"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			folders := extension.NewFolders(fixture.Seeded(t))
			spec := domainowned.Spec{SpaceID: fixture.Space, Key: "wt", Path: tc.path, State: domainfolder.Ready()}

			written, err := folders.Upsert(ctx, fixture.Extension, spec, 0)

			require.NoError(t, err)
			assert.Equal(t, tc.path, written.Path)
		})
	}
}

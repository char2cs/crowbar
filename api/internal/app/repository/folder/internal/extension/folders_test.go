package extension_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/extension"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainowned "github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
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
		{"the owner's folders", Extension, Space, []string{RepoKey}},
		{"another extension", "flow", Space, nil},
		{"another space", Extension, Other, nil},
	}
	folders := Seeded(t, Roots{}).Extension.Folders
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
			spec: domainowned.Spec{SpaceID: Space, Key: "wt", Path: worktreePath, State: domainfolder.Ready()},
		},
		{
			name:       "a new folder under an owned one",
			spec:       domainowned.Spec{SpaceID: Space, Key: "wt", Parent: RepoKey, Path: worktreePath, State: domainfolder.Ready()},
			wantParent: "repo",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			folders := Seeded(t, Roots{}).Extension.Folders

			written, err := folders.Upsert(context.Background(), Extension, tc.spec, 0)

			require.NoError(t, err)
			assert.Equal(t, string(tc.spec.Key), written.OwnerKey)
			assert.Equal(t, tc.wantParent, written.Parent)
			assert.NotEmpty(t, written.ID)
		})
	}
}

func TestExtensionFolders_UpsertKeepsTheIdentityOfAnExistingFolder(t *testing.T) {
	folders := Seeded(t, Roots{}).Extension.Folders
	spec := domainowned.Spec{SpaceID: Space, Key: RepoKey, Path: RepoPath, State: domainfolder.Ready()}

	written, err := folders.Upsert(context.Background(), Extension, spec, 0)

	require.NoError(t, err)
	assert.Equal(t, "repo", written.ID)
}

func TestExtensionFolders_UpsertRefusesAParentTheOwnerDoesNotHold(t *testing.T) {
	folders := Seeded(t, Roots{}).Extension.Folders
	spec := domainowned.Spec{SpaceID: Space, Key: "wt", Parent: "ghost", Path: worktreePath}

	_, err := folders.Upsert(context.Background(), Extension, spec, 0)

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
			folders := Seeded(t, Roots{}).Extension.Folders
			spec := domainowned.Spec{SpaceID: Space, Key: RepoKey, Path: RepoPath, State: domainfolder.Failed("boom")}

			_, err := folders.Upsert(context.Background(), Extension, spec, tc.rev)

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
		{"a folder whose path is gone", "wt", gone, []string{RepoKey}},
		{"a folder whose path still exists", "wt", (*testing.T).TempDir, []string{RepoKey}},
		{"a key the owner does not hold", "ghost", gone, []string{RepoKey, "wt"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			folders := Seeded(t, Roots{}).Extension.Folders
			spec := domainowned.Spec{SpaceID: Space, Key: "wt", Path: tc.path(t), State: domainfolder.Ready()}
			_, err := folders.Upsert(ctx, Extension, spec, 0)
			require.NoError(t, err)

			err = folders.Remove(ctx, Extension, Space, tc.key)

			require.NoError(t, err)
			listed, err := folders.List(ctx, Extension, Space)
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
		{"a path under the space", RepoPath},
		{"a path elsewhere", "/granted/elsewhere"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			folders := Seeded(t, Roots{}).Extension.Folders
			spec := domainowned.Spec{SpaceID: Space, Key: "wt", Path: tc.path, State: domainfolder.Ready()}

			written, err := folders.Upsert(ctx, Extension, spec, 0)

			require.NoError(t, err)
			assert.Equal(t, tc.path, written.Path)
		})
	}
}

func BenchmarkListFoldersInABusySpace(b *testing.B) {
	ctx := context.Background()
	repo := Seeded(b, Roots{Space: "/work"})
	for index := range 500 {
		id := thread.ID(fmt.Sprintf("busy-%d", index))
		require.NoError(b, repo.Place(ctx, Space, id, domainfolder.Placement{Folder: Loose}, Idle{}))
	}
	b.ReportAllocs()
	for b.Loop() {
		listed, err := repo.Extension.Folders.List(ctx, Extension, Space)
		require.NoError(b, err)
		require.Len(b, listed, 1)
	}
}

type oneCase struct {
	name  string
	owner domainextension.ID
	space string
	found bool
}

func (tc oneCase) check(
	t *testing.T,
	folders extensionfolder.Lister,
	held domainfolder.Folder,
) {
	t.Helper()
	ctx := context.Background()
	byKey, keyed, err := folders.ByKey(ctx, tc.owner, tc.space, domainfolder.Key(RepoKey))
	require.NoError(t, err)
	byID, identified, err := folders.ByID(ctx, tc.owner, tc.space, held.ID)
	require.NoError(t, err)

	assert.Equal(t, tc.found, keyed)
	assert.Equal(t, tc.found, identified)
	if !tc.found {
		held = domainfolder.Folder{}
	}
	assert.Equal(t, held, byKey)
	assert.Equal(t, held, byID)
}

func TestExtensionFolders_OneIsFoundByKeyOrID(t *testing.T) {
	folders := Seeded(t, Roots{}).Extension.Folders
	listed, err := folders.List(context.Background(), Extension, Space)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	tests := []oneCase{
		{"the owner's folder", Extension, Space, true},
		{"another extension", "flow", Space, false},
		{"another space", Extension, Other, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { tc.check(t, folders, listed[0]) })
	}
}

func TestExtensionFolders_AFolderTheUserFiledAwayStaysThereWhenWrittenBackAsListed(t *testing.T) {
	ctx := context.Background()
	repo := Seeded(t, Roots{})
	folders := repo.Extension.Folders
	spec := domainowned.Spec{SpaceID: Space, Key: "wt", Parent: RepoKey, Path: worktreePath, State: domainfolder.Ready()}
	written, err := folders.Upsert(ctx, Extension, spec, 0)
	require.NoError(t, err)
	_, err = repo.Move(ctx, Space, written.ID, InsideRepo, 0, Idle{})
	require.NoError(t, err)

	listed, found, err := folders.ByKey(ctx, Extension, Space, "wt")
	require.NoError(t, err)
	require.True(t, found)
	all, err := folders.List(ctx, Extension, Space)
	require.NoError(t, err)
	byID, found, err := folders.ByID(ctx, Extension, Space, written.ID)
	require.NoError(t, err)
	require.True(t, found)

	assert.Equal(t, "repo", listed.Parent, "the extension sees its own folder above the user's")
	assert.Equal(t, "repo", byID.Parent)
	assert.Contains(t, all, listed)

	spec.Style.Label = "renamed"
	rewritten, err := folders.Upsert(ctx, Extension, spec, listed.Rev)
	require.NoError(t, err)
	assert.Equal(t, "repo", rewritten.Parent)

	stored, found, err := repo.Folder(ctx, Space, written.ID)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, InsideRepo, stored.Parent)
}

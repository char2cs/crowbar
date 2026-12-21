package space_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/double/world"
	"github.com/char2cs/crowbar/extensions/git/internal/app/space"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	fakefault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakefolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	hostspace "github.com/char2cs/crowbar/extensions/git/internal/host/space"
)

func worktreeSpec(
	spaceID string,
	root string,
	path string,
) fakefolder.Spec {
	return fakefolder.Spec{SpaceID: spaceID, Key: "repo:" + root + "/wt:" + path, Path: &path}
}

type ownedRootsAddTheDirectoryOfEachWorktreeOutsideTheSpaceRootCase struct {
	name    string
	space   string
	folders []fakefolder.Spec
	want    []string
	wantErr bool
}

func (tc ownedRootsAddTheDirectoryOfEachWorktreeOutsideTheSpaceRootCase) run(t *testing.T) {
	known := []types.SpaceInfo{
		{ID: "s1", Name: "One", Root: "/work/one"},
		{ID: "s2", Name: "Two", Root: "/work/two"},
		{ID: "s4", Name: "Four", Root: "/"},
	}
	folders := fakefolder.NewFolders(fakefault.NewFaults(), t.TempDir())
	for _, spec := range tc.folders {
		if _, err := folders.Upsert(spec, nil); err != nil {
			t.Fatal(err)
		}
	}
	reader, _, _ := hostfolder.New(fakefolder.Table(folders))
	roots := space.OwnedRoots{
		Space:   space.Roots{Spaces: hostspace.New(world.SpaceTable(known, types.ErrorNotFound("s3")))},
		Folders: reader,
	}
	got, err := roots.Roots(tc.space)
	if (err != nil) != tc.wantErr || !slices.Equal(got, tc.want) {
		t.Fatalf("roots = %v, err = %v", got, err)
	}
}

func TestOwnedRootsAddTheDirectoryOfEachWorktreeOutsideTheSpaceRoot(t *testing.T) {
	tests := []ownedRootsAddTheDirectoryOfEachWorktreeOutsideTheSpaceRootCase{
		{name: "no folders", space: "s1", want: []string{"/work/one"}},
		{name: "unknown Space", space: "s3", wantErr: true},
		{
			name:  "worktree outside the Space root adds its directory",
			space: "s1",
			folders: []fakefolder.Spec{
				worktreeSpec("s1", "/work/one", "/home/.crowbar/spaces/s1/git/feat.1"),
				worktreeSpec("s1", "/work/one", "/work/one/inside"),
				worktreeSpec("s2", "/work/two", "/home/.crowbar/spaces/s2/git/other.1"),
			},
			want: []string{"/work/one", "/home/.crowbar/spaces/s1/git"},
		},
		{
			name:    "worktree below a Space rooted at the filesystem root adds nothing",
			space:   "s4",
			folders: []fakefolder.Spec{worktreeSpec("s4", "/", "/work/feat.1")},
			want:    []string{"/"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

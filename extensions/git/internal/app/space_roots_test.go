package app_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

type rootsCase struct {
	name    string
	space   string
	folders []fake.FolderSpec
	want    []string
	wantErr bool
}

func (tc rootsCase) run(t *testing.T) {
	known := []types.SpaceInfo{{ID: "s1", Name: "One", Root: "/work/one"}, {ID: "s2", Name: "Two", Root: "/work/two"}, {ID: "s4", Name: "Four", Root: "/"}}
	store := fake.NewFolders(fake.NewFaults(), t.TempDir())
	for _, spec := range tc.folders {
		if _, err := store.Upsert(spec, nil); err != nil {
			t.Fatal(err)
		}
	}
	roots := app.NewSpaceRoots(tspaceTableOver(known, types.ErrorNotFound("s3")), tfolderTableOver(store))
	got, err := roots.Roots(tc.space)
	if (err != nil) != tc.wantErr || !slices.Equal(got, tc.want) {
		t.Fatalf("roots = %v, err = %v", got, err)
	}
}

func TestSpaceRootsAreTheRootOfTheSpaceAskedFor(t *testing.T) {
	cases := []rootsCase{
		{name: "first Space", space: "s1", want: []string{"/work/one"}},
		{name: "second Space", space: "s2", want: []string{"/work/two"}},
		{name: "unknown Space", space: "s3", wantErr: true},
		{
			name:  "worktree outside the Space root adds its directory",
			space: "s1",
			folders: []fake.FolderSpec{
				worktreeSpec("s1", "/work/one", "/home/.crowbar/spaces/s1/git/feat.1"),
				worktreeSpec("s1", "/work/one", "/work/one/inside"),
				worktreeSpec("s2", "/work/two", "/home/.crowbar/spaces/s2/git/other.1"),
			},
			want: []string{"/work/one", "/home/.crowbar/spaces/s1/git"},
		},
		{
			name:    "worktree below a Space rooted at the filesystem root adds nothing",
			space:   "s4",
			folders: []fake.FolderSpec{worktreeSpec("s4", "/", "/work/feat.1")},
			want:    []string{"/"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func worktreeSpec(
	space string,
	root string,
	path string,
) fake.FolderSpec {
	return fake.FolderSpec{SpaceID: space, Key: "repo:" + root + "/wt:" + path, Path: &path}
}

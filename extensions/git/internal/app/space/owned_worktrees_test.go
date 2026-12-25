package space_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/space"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type listedFolders struct {
	folders []spec.Folder
	failure error
}

func (l listedFolders) List(string) (
	folders []spec.Folder,
	err error,
) {
	return l.folders, l.failure
}

type ownedWorktreesCase struct {
	name    string
	source  listedFolders
	want    []string
	wantErr error
}

func (tc ownedWorktreesCase) run(t *testing.T) {
	got, err := space.NewOwnedWorktrees(tc.source, tc.source).Worktrees("s1")
	if !errors.Is(err, tc.wantErr) || !slices.Equal(got, tc.want) {
		t.Fatalf("paths = %v, err = %v", got, err)
	}
}

func folderAt(
	key string,
	path string,
) spec.Folder {
	return spec.Folder{Spec: spec.Spec{Key: key, Path: &path}}
}

func TestOwnedWorktreesAreThePathsOfTheWorktreeFolders(t *testing.T) {
	unreadable := errors.New("folders")
	cases := []ownedWorktreesCase{
		{name: "no folders"},
		{
			name: "every worktree and branch folder with a path",
			source: listedFolders{folders: []spec.Folder{
				folderAt("repo:/r", "/r"),
				folderAt("repo:/r/wt:/w", "/w"),
				folderAt("repo:/r/branch:dev", "/d"),
				folderAt("notes", "/n"),
				{Spec: spec.Spec{Key: "repo:/r/wt:/gone"}},
				{Spec: spec.Spec{Key: "repo:/r/branch:held"}},
			}},
			want: []string{"/w", "/d"},
		},
		{name: "unreadable folders", source: listedFolders{failure: unreadable}, wantErr: unreadable},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestStoredWorktreesAreThoseOfTheRepositoryAskedFor(t *testing.T) {
	source := listedFolders{folders: []spec.Folder{
		folderAt("repo:/r/wt:/w", "/w"),
		folderAt("repo:/other/wt:/o", "/o"),
		folderAt("repo:/r", "/r"),
	}}

	got, err := space.NewOwnedWorktrees(source, source).Stored("s1", "/r/")

	if err != nil || !slices.Equal(got, []string{"/w"}) {
		t.Fatalf("paths = %v, err = %v", got, err)
	}
}

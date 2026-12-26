package lifecycle_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
)

func sample() lifecycle.Tree {
	return lifecycle.Tree{
		{Key: "repo", Kind: kind.Repo},
		{Key: "a", Parent: "repo", Kind: kind.Worktree},
		{Key: "u", Parent: "a", Kind: kind.User},
		{Key: "b", Parent: "u", Kind: kind.Worktree},
		{Key: "c", Parent: "repo", Kind: kind.Worktree},
		{Key: "orphan", Parent: "gone", Kind: kind.Worktree},
		{Key: "p", Parent: "q", Kind: kind.User},
		{Key: "q", Parent: "p", Kind: kind.User},
		{Key: "looped", Parent: "p", Kind: kind.Worktree},
	}
}

type findCase struct {
	name  string
	key   string
	found bool
}

func (tc findCase) run(t *testing.T) {
	folder, found := sample().Find(tc.key)
	failed := found != tc.found || (found && folder.Key != tc.key)
	if failed {
		t.Fatalf("Find(%q) = %+v, %v", tc.key, folder, found)
	}
}

func TestFind(t *testing.T) {
	cases := []findCase{
		{name: "a present key", key: "a", found: true},
		{name: "a missing key", key: "nope"},
		{name: "an empty key", key: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type ownedParentCase struct {
	name   string
	key    string
	parent string
}

func (tc ownedParentCase) run(t *testing.T) {
	folder, _ := sample().Find(tc.key)
	parent, found := sample().OwnedParent(folder)
	if found != (tc.parent != "") || parent.Key != tc.parent {
		t.Fatalf("OwnedParent(%q) = %q, %v, want %q", tc.key, parent.Key, found, tc.parent)
	}
}

func TestOwnedParent(t *testing.T) {
	cases := []ownedParentCase{
		{name: "a direct owned parent", key: "a", parent: "repo"},
		{name: "a user folder is skipped", key: "b", parent: "a"},
		{name: "the root has no parent", key: "repo"},
		{name: "a missing parent", key: "orphan"},
		{name: "a parent loop", key: "looped"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type hasOwnedChildCase struct {
	name string
	key  string
	want bool
}

func (tc hasOwnedChildCase) run(t *testing.T) {
	if got := sample().HasOwnedChild(tc.key); got != tc.want {
		t.Fatalf("HasOwnedChild(%q) = %v, want %v", tc.key, got, tc.want)
	}
}

func TestHasOwnedChild(t *testing.T) {
	cases := []hasOwnedChildCase{
		{name: "an owned child directly under", key: "repo", want: true},
		{name: "an owned child beneath a user folder", key: "a", want: true},
		{name: "a user folder is not an owner", key: "u"},
		{name: "a leaf", key: "c"},
		{name: "an unknown key", key: "nope"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type listing struct {
	folders []kind.Folder
	err     error
}

func (l listing) List(string) (
	folders []kind.Folder,
	err error,
) {
	return l.folders, l.err
}

func (listing) SetState(
	string,
	string,
	kind.State,
) error {
	return nil
}

func (listing) Move(
	string,
	string,
	string,
) error {
	return nil
}

type loadCase struct {
	name    string
	source  listing
	length  int
	failure error
}

func (tc loadCase) run(t *testing.T) {
	loaded, err := lifecycle.LoadTree(tc.source, "space")
	if !errors.Is(err, tc.failure) || len(loaded) != tc.length {
		t.Fatalf("Load = %d folders, %v", len(loaded), err)
	}
}

func TestLoad(t *testing.T) {
	boom := errors.New("boom")
	cases := []loadCase{
		{name: "the listed folders", source: listing{folders: sample()}, length: len(sample())},
		{name: "a failed listing", source: listing{err: boom}, failure: boom},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

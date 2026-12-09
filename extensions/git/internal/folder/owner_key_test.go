package folder_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

const (
	appRoot  = "/work/app"
	deepPath = "/home/u/.crowbar/spaces/s/git/feat.1"
)

func TestKeysRoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		owner folder.Owner
	}{
		{"repo", folder.RepoKey(appRoot), folder.Owner{Kind: folder.KindRepo, Root: appRoot}},
		{"worktree", folder.WorktreeKey(appRoot, deepPath), folder.Owner{Kind: folder.KindWorktree, Root: appRoot, Path: deepPath}},
		{"placeholder", folder.BranchKey(appRoot, "release/1.0"), folder.Owner{Kind: folder.KindPlaceholder, Root: appRoot, Branch: "release/1.0"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			requireOwner(t, test.key, test.owner)
		})
	}
}

func requireOwner(
	t *testing.T,
	key string,
	want folder.Owner,
) {
	t.Helper()
	owner, found := folder.ParseKey(key)
	if !found || owner != want {
		t.Fatalf("ParseKey(%q) = %+v, %v; want %+v", key, owner, found, want)
	}
}

func TestKeyFormats(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"repo", folder.RepoKey("/r"), "repo:/r"},
		{"worktree", folder.WorktreeKey("/r", "/w"), "repo:/r/wt:/w"},
		{"branch", folder.BranchKey("/r", "main"), "repo:/r/branch:main"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			requireText(t, test.got, test.want)
		})
	}
}

func requireText(
	t *testing.T,
	got string,
	want string,
) {
	t.Helper()
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestParseKeyRejectsForeignKeys(t *testing.T) {
	for _, key := range []string{"", "user:folder", "wt:/x"} {
		t.Run(key, func(t *testing.T) {
			requireForeign(t, key)
		})
	}
}

func requireForeign(
	t *testing.T,
	key string,
) {
	t.Helper()
	if _, found := folder.ParseKey(key); found {
		t.Fatalf("ParseKey(%q) found", key)
	}
}

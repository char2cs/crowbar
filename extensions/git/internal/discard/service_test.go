package discard_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/risk"
	discardtree "github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
)

const (
	space       = "space-1"
	repoKey     = "repo:/r"
	otherKey    = "repo:/q"
	aKey        = "wt:a"
	bKey        = "wt:b"
	cKey        = "wt:c"
	lockedKey   = "wt:l"
	holderKey   = "ph:p"
	userKey     = "user:u"
	defaultKey  = "wt:d"
	otherWtKey  = "wt:q1"
	checkedJSON = `{"kind":"discard","checked":true}`
)

func tree() []discardtree.Folder {
	return []discardtree.Folder{
		{Key: repoKey, Kind: discardtree.KindRepo, Root: "/r", Path: "/r", Branch: "main"},
		worktreeFolder(aKey, repoKey, "/crowbar/a", "feat/a"),
		worktreeFolder(bKey, aKey, "/crowbar/b", "feat/b"),
		lockedFolder(lockedKey, aKey, "/crowbar/l", "protected"),
		worktreeFolder(cKey, lockedKey, "/crowbar/c", "feat/c"),
		{Key: holderKey, Parent: aKey, Kind: discardtree.KindPlaceholder, Root: "/r", Branch: "feat/p"},
		{Key: userKey, Parent: aKey, Kind: discardtree.KindUser},
		worktreeFolder(defaultKey, repoKey, "/crowbar/d", "main"),
		{Key: otherKey, Kind: discardtree.KindRepo, Root: "/q", Path: "/q", Branch: "main"},
		{Key: otherWtKey, Parent: otherKey, Kind: discardtree.KindWorktree, Root: "/q", Path: "/crowbar/q1", Branch: "feat/q"},
	}
}

func worktreeFolder(
	key string,
	parent string,
	path string,
	branch string,
) discardtree.Folder {
	return discardtree.Folder{Key: key, Parent: parent, Kind: discardtree.KindWorktree, Root: "/r", Path: path, Branch: branch}
}

func lockedFolder(
	key string,
	parent string,
	path string,
	branch string,
) discardtree.Folder {
	folder := worktreeFolder(key, parent, path, branch)
	folder.Locked = true
	return folder
}

func riskKey(
	worktree string,
	drop string,
) string {
	return worktree + "|" + drop
}

func requireCalls(
	t *testing.T,
	got []string,
	want []string,
) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("calls:\n got  %s\n want %s", fmt.Sprint(got), fmt.Sprint(want))
	}
}

func requireError[E error](
	t *testing.T,
	err error,
) (target E) {
	t.Helper()
	if !errors.As(err, &target) {
		t.Fatalf("error = %v, want %T", err, target)
	}
	return target
}

func requireQueries(
	t *testing.T,
	got []risk.RiskQuery,
	want []risk.RiskQuery,
) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("risk queries:\n got  %+v\n want %+v", got, want)
	}
}

func labelled(
	key string,
	label string,
) func(*world) {
	return func(w *world) {
		seedCounts(w)
		w.edit(key, func(f *discardtree.Folder) { f.Label = label })
	}
}

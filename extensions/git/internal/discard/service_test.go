package discard_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	discardrequest "github.com/char2cs/crowbar/extensions/git/internal/discard/request"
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

func TestDiscardTearsDownEachRowByItsKind(t *testing.T) {
	cases := []discardCase{
		{
			name:    "a ticked box drops only the discarded branch, after its worktree",
			setup:   nothing,
			request: discardrequest.Request{Space: space, Key: bKey, DropBranch: true},
			wantCalls: []string{
				"operation.start git.discard wt:b",
				"operation.save " + checkedJSON,
				"folder.remove wt:b",
				"worktree.force /crowbar/b",
				"git /r branch -D feat/b",
				"operation.finish ok",
			},
			wantRisks: []risk.RiskQuery{{Repo: "/r", Worktree: "/crowbar/b", Forced: true, DropBranch: "feat/b"}},
		},
		{
			name:    "a default-branch worktree re-attaches the main checkout and never drops",
			setup:   nothing,
			request: discardrequest.Request{Space: space, Key: defaultKey, DropBranch: true},
			wantCalls: []string{
				"operation.start git.discard wt:d",
				"operation.save " + checkedJSON,
				"folder.remove wt:d",
				"worktree.force /crowbar/d",
				"reattach /r main",
				"operation.finish ok",
			},
			wantRisks: []risk.RiskQuery{{Repo: "/r", Worktree: "/crowbar/d", Forced: true}},
		},
		{
			name:    "a placeholder with no path is records only",
			setup:   func(w *world) { w.seed(holderKey, discardtree.Thread{ID: "t-p"}) },
			request: request(holderKey),
			wantCalls: []string{
				"thread.delete t-p",
				"folder.remove ph:p",
			},
		},
		{
			name: "a checkout git did not create is left and never counted",
			setup: func(w *world) {
				w.edit(bKey, func(folder *discardtree.Folder) { folder.Path = "/home/me/own" })
			},
			request: request(bKey),
			wantCalls: []string{
				"folder.remove wt:b",
				"worktree.remove /home/me/own",
			},
		},
		{
			name:    "a failed branch delete is logged and the discard goes on",
			setup:   func(w *world) { w.gitExit = 1 },
			request: discardrequest.Request{Space: space, Key: bKey, DropBranch: true},
			wantCalls: []string{
				"operation.start git.discard wt:b",
				"operation.save " + checkedJSON,
				"folder.remove wt:b",
				"worktree.force /crowbar/b",
				"git /r branch -D feat/b",
				"operation.finish ok",
			},
			wantRisks: []risk.RiskQuery{{Repo: "/r", Worktree: "/crowbar/b", Forced: true, DropBranch: "feat/b"}},
			wantWarn:  true,
		},
		{
			name:    "an unreadable default branch",
			setup:   failing("default-branch"),
			request: request(aKey),
			wantErr: requireIs(errBoom),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestDiscardWalksTheSubtreeDepthFirstKeepingLockedDescendants(t *testing.T) {
	cases := []discardCase{
		{
			name:    "children before parents, locked rows kept and re-parented first",
			setup:   seedSubtree,
			request: request(aKey),
			wantCalls: []string{
				"operation.start git.discard wt:a",
				"operation.save " + checkedJSON,
				"folder.reparent wt:l repo:/r",
				"thread.delete t-b",
				"folder.remove wt:b",
				"worktree.force /crowbar/b",
				"thread.delete t-c",
				"folder.remove wt:c",
				"worktree.force /crowbar/c",
				"thread.delete t-p",
				"folder.remove ph:p",
				"thread.delete t-a",
				"folder.remove wt:a",
				"worktree.force /crowbar/a",
				"operation.finish ok",
			},
			wantRisks: subtreeQueries(),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

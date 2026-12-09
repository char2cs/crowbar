package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

func TestDiscardTearsDownEachRowByItsKind(t *testing.T) {
	cases := []discardCase{
		{
			name:    "a ticked box drops only the discarded branch, after its worktree",
			setup:   nothing,
			request: discard.Request{Space: space, Key: bKey, DropBranch: true},
			wantCalls: []string{
				"operation.start git.discard wt:b",
				"operation.save " + checkedJSON,
				"worktree.force /crowbar/b",
				"git /r branch -D feat/b",
				"folder.remove wt:b",
				"operation.finish ok",
			},
			wantRisks: []discard.RiskQuery{{Repo: "/r", Worktree: "/crowbar/b", Forced: true, DropBranch: "feat/b"}},
		},
		{
			name:    "a default-branch worktree re-attaches the main checkout and never drops",
			setup:   nothing,
			request: discard.Request{Space: space, Key: defaultKey, DropBranch: true},
			wantCalls: []string{
				"operation.start git.discard wt:d",
				"operation.save " + checkedJSON,
				"worktree.force /crowbar/d",
				"reattach /r main",
				"folder.remove wt:d",
				"operation.finish ok",
			},
			wantRisks: []discard.RiskQuery{{Repo: "/r", Worktree: "/crowbar/d", Forced: true}},
		},
		{
			name:    "a placeholder with no path is records only",
			setup:   func(w *world) { w.seed(holderKey, discard.Thread{ID: "t-p"}) },
			request: request(holderKey),
			wantCalls: []string{
				"thread.delete t-p",
				"folder.remove ph:p",
			},
		},
		{
			name: "a checkout git did not create is left and never counted",
			setup: func(w *world) {
				w.edit(bKey, func(folder *discard.Folder) { folder.Path = "/home/me/own" })
			},
			request: request(bKey),
			wantCalls: []string{
				"worktree.remove /home/me/own",
				"folder.remove wt:b",
			},
		},
		{
			name:    "a failed branch delete is logged and the discard goes on",
			setup:   func(w *world) { w.gitExit = 1 },
			request: discard.Request{Space: space, Key: bKey, DropBranch: true},
			wantCalls: []string{
				"operation.start git.discard wt:b",
				"operation.save " + checkedJSON,
				"worktree.force /crowbar/b",
				"git /r branch -D feat/b",
				"folder.remove wt:b",
				"operation.finish ok",
			},
			wantRisks: []discard.RiskQuery{{Repo: "/r", Worktree: "/crowbar/b", Forced: true, DropBranch: "feat/b"}},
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

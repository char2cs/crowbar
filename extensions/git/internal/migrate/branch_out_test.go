package migrate_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/migration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/internal/fixture/rootfix"
)

func TestRunReissuesEachPendingBranchOut(t *testing.T) {
	r := newRig(t)
	r.provide(entry("move/"+repoKey+"/"+threadID, `{"threadId":"`+threadID+`","branch":"feat/x","base":"abc"}`))
	if err := r.service.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	allocations := r.host.Folders.Allocations()
	rootfix.RequireEqual(t, len(allocations), 1)
	rootfix.RequireEqual(t, allocations[0].SpaceID, spaceID)
	rootfix.RequireEqual(t, allocations[0].Hint, "feat-x")
	moves := r.host.Threads.Moves()
	rootfix.RequireEqual(t, len(moves), 1)
	rootfix.RequireEqual(t, moves[0].ID, threadID)
	rootfix.RequireEqual(t, moves[0].Folder, "repo:/work/app/wt:"+allocations[0].Path)
	rootfix.RequireEqual(t, *moves[0].Prepare, cutAction)
	rootfix.RequireEqual(t, *moves[0].PrepareValues, `{"branch":"feat/x"}`)
	notice := r.host.Decorations.Get(view.Target{Kind: view.TargetThread, ID: threadID}, noticeLabel)[0].Notice
	rootfix.RequireEqual(t, notice.Text, becoming)
	rootfix.RequireEqual(t, *notice.TurnID, turnID)
	rootfix.RequireEqual(t, notice.Params[0].Value, "feat/x")
}

func TestRunAcceptsABranchOutFromAWorktree(t *testing.T) {
	r := newRig(t)
	r.provide(entry("move/"+worktreeKey+"/"+threadID, `{"threadId":"`+threadID+`","branch":"feat"}`))
	if err := r.service.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	rootfix.RequireEqual(t, strings.HasPrefix(r.host.Threads.Moves()[0].Folder, "repo:/work/app/wt:"), true)
}

func TestRunSkipsWhatCannotBeApplied(t *testing.T) {
	cases := []struct {
		name  string
		entry migration.HandoffEntry
	}{
		{name: "thread already gone", entry: entry("move/"+repoKey+"/gone", `{"threadId":"gone","branch":"feat"}`)},
		{name: "no branch name", entry: entry("move/"+repoKey+"/"+threadID, `{"threadId":"`+threadID+`"}`)},
		{name: "unknown namespace", entry: entry("other/"+repoKey, `{}`)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireSkipped(t, tc.entry)
		})
	}
}

func requireSkipped(
	t *testing.T,
	handed migration.HandoffEntry,
) {
	t.Helper()
	r := newRig(t)
	r.provide(handed)
	rootfix.RequireEqual(t, r.service.Run(), nil)
	rootfix.RequireEqual(t, len(r.host.Threads.Moves()), 0)
	rootfix.RequireEqual(t, len(r.keys()), 0)
}

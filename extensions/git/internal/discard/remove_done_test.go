package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

type repoCase struct {
	name      string
	setup     func(*world)
	request   discard.RepoRequest
	wantCalls []string
	wantErr   func(*testing.T, error)
	wantRisks []discard.RiskQuery
}

func repoRequest(
	key string,
	consent discard.Consent,
) discard.RepoRequest {
	return discard.RepoRequest{Space: space, Key: key, Consent: consent}
}

func seedRepo(w *world) {
	seedSubtree(w)
	w.seed(repoKey, discard.Thread{ID: "t-r"})
}

func failingRepo(call string) func(*world) {
	return func(w *world) {
		seedRepo(w)
		w.failures[call] = errBoom
	}
}

func repoRisks() []discard.RiskQuery {
	return []discard.RiskQuery{
		{Repo: "/r", Worktree: "/crowbar/b", Forced: true},
		{Repo: "/r", Worktree: "/crowbar/c", Forced: true},
		{Repo: "/r", Worktree: "/crowbar/l"},
		{Repo: "/r", Worktree: "/crowbar/a", Forced: true},
		{Repo: "/r", Worktree: "/crowbar/d", Forced: true},
	}
}

func repoRemoval() []string {
	return []string{
		"thread.delete t-b",
		"worktree.force /crowbar/b",
		"folder.remove wt:b",
		"thread.delete t-c",
		"worktree.force /crowbar/c",
		"folder.remove wt:c",
		"worktree.remove /crowbar/l",
		"folder.remove wt:l",
		"thread.delete t-p",
		"folder.remove ph:p",
		"thread.delete t-a",
		"worktree.force /crowbar/a",
		"folder.remove wt:a",
		"worktree.force /crowbar/d",
		"reattach /r main",
		"folder.remove wt:d",
		"thread.delete t-r",
		"folder.remove repo:/r",
	}
}

func TestRemoveDoneRemovesEveryWorktreeAndTheRepoRow(t *testing.T) {
	cases := []repoCase{
		{
			name:      "every worktree goes, locked ones without force, then the repo row",
			setup:     seedRepo,
			request:   repoRequest(repoKey, discard.ConsentKeep),
			wantCalls: repoRemoval(),
			wantRisks: repoRisks(),
		},
		{
			name:      "consent to lose work skips the check",
			setup:     func(w *world) { seedRepo(w); atRisk(w) },
			request:   repoRequest(repoKey, discard.ConsentDiscard),
			wantCalls: repoRemoval(),
		},
		{
			name:      "an absent consent checks like keep",
			setup:     func(w *world) { seedRepo(w); atRisk(w) },
			request:   repoRequest(repoKey, ""),
			wantErr:   requireWorkAtRisk("2 uncommitted files · 1 unmerged commit"),
			wantRisks: repoRisks(),
		},
		{
			name:    "a working thread in the repo row",
			setup:   running(repoKey),
			request: repoRequest(repoKey, discard.ConsentKeep),
			wantErr: requireIs(discard.ErrWorking),
		},
		{
			name:    "a working thread in a worktree",
			setup:   running(cKey),
			request: repoRequest(repoKey, discard.ConsentDiscard),
			wantErr: requireIs(discard.ErrWorking),
		},
		{
			name:    "a busy worktree",
			setup:   busy(defaultKey),
			request: repoRequest(repoKey, discard.ConsentDiscard),
			wantErr: requireType[discard.BusyError],
		},
		{
			name:    "an unknown row",
			setup:   nothing,
			request: repoRequest("repo:/none", discard.ConsentKeep),
			wantErr: requireType[discard.NotFoundError],
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (tc repoCase) run(t *testing.T) {
	w := newWorld()
	tc.setup(w)
	err := w.service().RemoveDone(tc.request)
	requireOutcome(t, err, tc.wantErr)
	requireCalls(t, w.calls, tc.wantCalls)
	requireQueries(t, w.queries, tc.wantRisks)
}

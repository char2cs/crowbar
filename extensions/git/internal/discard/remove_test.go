package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

func (tc repoCase) runSpace(t *testing.T) {
	w := newWorld()
	tc.setup(w)
	err := w.service().Remove(tc.request)
	requireOutcome(t, err, tc.wantErr)
	requireCalls(t, w.calls, tc.wantCalls)
	requireQueries(t, w.queries, tc.wantRisks)
}

func spaceRisks() []discard.RiskQuery {
	return append(repoRisks(), discard.RiskQuery{Repo: "/q", Worktree: "/crowbar/q1", Forced: true})
}

func TestRemoveSumsWorkAtRiskOverEveryRepoBeforeStoppingAnything(t *testing.T) {
	cases := []repoCase{
		{
			name:      "nothing at risk removes the repo, deleting working threads too",
			setup:     func(w *world) { seedRepo(w); w.seed(bKey, discard.Thread{ID: "t-b", Running: true}) },
			request:   repoRequest(repoKey, discard.ConsentKeep),
			wantCalls: repoRemoval(),
			wantRisks: spaceRisks(),
		},
		{
			name: "work at risk in another repo refuses with its count",
			setup: func(w *world) {
				seedRepo(w)
				w.risks[riskKey("/crowbar/q1", "")] = discard.Risk{UncommittedFiles: 1}
			},
			request:   repoRequest(repoKey, discard.ConsentKeep),
			wantErr:   requireWorkAtRisk("1 uncommitted file"),
			wantRisks: spaceRisks(),
		},
		{
			name: "counts add up across repos",
			setup: func(w *world) {
				atRisk(w)
				w.risks[riskKey("/crowbar/q1", "")] = discard.Risk{UnmergedCommits: 2}
			},
			request:   repoRequest(otherKey, discard.ConsentKeep),
			wantErr:   requireWorkAtRisk("2 uncommitted files · 3 unmerged commits"),
			wantRisks: spaceRisks(),
		},
		{
			name: "a root whose key git cannot parse holds no repository and is nothing to tear down",
			setup: func(w *world) {
				seedRepo(w)
				w.folders = append(w.folders, discard.Folder{Key: "board-1", Kind: discard.KindUser})
			},
			request: repoRequest("board-1", discard.ConsentKeep),
		},
		{
			name:    "a busy folder of the Space refuses with nothing removed",
			setup:   busy(otherWtKey),
			request: repoRequest(repoKey, discard.ConsentKeep),
			wantErr: requireType[discard.BusyError],
		},
		{
			name:    "consent to lose work removes only the called repo with no check",
			setup:   func(w *world) { seedRepo(w); atRisk(w) },
			request: repoRequest(otherKey, discard.ConsentDiscard),
			wantCalls: []string{
				"folder.remove wt:q1",
				"worktree.force /crowbar/q1",
				"folder.remove repo:/q",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.runSpace)
	}
}

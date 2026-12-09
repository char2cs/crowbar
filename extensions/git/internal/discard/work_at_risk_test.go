package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

type countCase struct {
	name      string
	setup     func(*world)
	request   discard.CountRequest
	want      discard.Risk
	wantErr   func(*testing.T, error)
	wantRisks []discard.RiskQuery
}

func seedCounts(w *world) {
	w.risks[riskKey("/crowbar/b", "")] = discard.Risk{UncommittedFiles: 2}
	w.risks[riskKey("/crowbar/c", "")] = discard.Risk{UncommittedFiles: 1}
	w.risks[riskKey("/crowbar/a", "")] = discard.Risk{UnmergedCommits: 1}
	w.risks[riskKey("/crowbar/a", "feat/a")] = discard.Risk{UnmergedCommits: 4}
	w.risks[riskKey("/crowbar/l", "")] = discard.Risk{UncommittedFiles: 7}
	w.risks[riskKey("/crowbar/d", "")] = discard.Risk{UnmergedCommits: 5}
}

func TestWorkAtRiskCountsEachVariant(t *testing.T) {
	cases := []countCase{
		{
			name:    "box unticked keeps the branch",
			setup:   seedCounts,
			request: discard.CountRequest{Space: space, Key: aKey},
			want:    discard.Risk{UncommittedFiles: 3, UnmergedCommits: 1},
			wantRisks: []discard.RiskQuery{
				{Repo: "/r", Worktree: "/crowbar/b", Forced: true},
				{Repo: "/r", Worktree: "/crowbar/c", Forced: true},
				{Repo: "/r", Worktree: "/crowbar/a", Forced: true},
			},
		},
		{
			name:    "box ticked adds the branch tip of the discarded row only",
			setup:   seedCounts,
			request: discard.CountRequest{Space: space, Key: aKey, DropBranch: true},
			want:    discard.Risk{UncommittedFiles: 3, UnmergedCommits: 4},
			wantRisks: []discard.RiskQuery{
				{Repo: "/r", Worktree: "/crowbar/b", Forced: true},
				{Repo: "/r", Worktree: "/crowbar/c", Forced: true},
				{Repo: "/r", Worktree: "/crowbar/a", Forced: true, DropBranch: "feat/a"},
			},
		},
		{
			name:    "a repo sums its keep-branch count over every worktree, locked ones included",
			setup:   seedCounts,
			request: discard.CountRequest{Space: space, Key: repoKey, DropBranch: true},
			want:    discard.Risk{UncommittedFiles: 10, UnmergedCommits: 6},
			wantRisks: []discard.RiskQuery{
				{Repo: "/r", Worktree: "/crowbar/b", Forced: true},
				{Repo: "/r", Worktree: "/crowbar/c", Forced: true},
				{Repo: "/r", Worktree: "/crowbar/l"},
				{Repo: "/r", Worktree: "/crowbar/a", Forced: true},
				{Repo: "/r", Worktree: "/crowbar/d", Forced: true},
			},
		},
		{
			name:    "a placeholder has nothing at risk",
			setup:   seedCounts,
			request: discard.CountRequest{Space: space, Key: holderKey},
		},
		{
			name:    "an unknown row",
			setup:   nothing,
			request: discard.CountRequest{Space: space, Key: "wt:none"},
			wantErr: requireType[discard.NotFoundError],
		},
		{
			name:    "a locked row",
			setup:   nothing,
			request: discard.CountRequest{Space: space, Key: lockedKey},
			wantErr: requireType[discard.RefusedError],
		},
		{
			name:      "a failing assessment",
			setup:     failing("risks"),
			request:   discard.CountRequest{Space: space, Key: bKey},
			wantErr:   requireIs(errBoom),
			wantRisks: []discard.RiskQuery{{Repo: "/r", Worktree: "/crowbar/b", Forced: true}},
		},
		{
			name:    "a failing listing",
			setup:   failing("folders.list"),
			request: discard.CountRequest{Space: space, Key: bKey},
			wantErr: requireIs(errBoom),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (tc countCase) run(t *testing.T) {
	w := newWorld()
	tc.setup(w)
	got, err := w.service().WorkAtRisk(tc.request)
	requireOutcome(t, err, tc.wantErr)
	if got != tc.want {
		t.Fatalf("risk = %+v, want %+v", got, tc.want)
	}
	requireQueries(t, w.queries, tc.wantRisks)
	requireCalls(t, w.calls, nil)
}

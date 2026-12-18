package discard_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/risk"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/discard"
)

type riskMerge struct {
	requests []merge.RiskRequest
	risk     merge.Risk
	err      error
}

func (m *riskMerge) WorkAtRisk(req merge.RiskRequest) (
	risk merge.Risk,
	err error,
) {
	m.requests = append(m.requests, req)
	return m.risk, m.err
}

type riskCase struct {
	name        string
	query       risk.RiskQuery
	source      riskMerge
	wantRequest merge.RiskRequest
	wantRisk    risk.Risk
	wantErr     error
}

func checkRisk(
	t *testing.T,
	tc riskCase,
) {
	source := tc.source
	deps := wire.NewDeps(wire.Ports{Merge: &source})
	got, err := deps.Risks.Assess(tc.query)
	if got != tc.wantRisk || !errors.Is(err, tc.wantErr) {
		t.Fatalf("assess = (%+v, %v), want (%+v, %v)", got, err, tc.wantRisk, tc.wantErr)
	}
	if !reflect.DeepEqual(source.requests, []merge.RiskRequest{tc.wantRequest}) {
		t.Fatalf("requests = %+v, want %+v", source.requests, tc.wantRequest)
	}
}

func TestRisksAssessThroughMergeWorkAtRisk(t *testing.T) {
	cases := []riskCase{
		{
			"forced removal",
			risk.RiskQuery{Repo: "/r", Worktree: "/w", Forced: true, DropBranch: "feat"},
			riskMerge{risk: merge.Risk{UncommittedFiles: 2, UnmergedCommits: 3}},
			merge.RiskRequest{Repo: "/r", Worktree: "/w", Removal: merge.RemovalForced, DropBranch: "feat"},
			risk.Risk{UncommittedFiles: 2, UnmergedCommits: 3},
			nil,
		},
		{
			"plain removal",
			risk.RiskQuery{Repo: "/r", Worktree: "/w"},
			riskMerge{},
			merge.RiskRequest{Repo: "/r", Worktree: "/w", Removal: merge.RemovalPlain},
			risk.Risk{},
			nil,
		},
		{
			"merge failure",
			risk.RiskQuery{Repo: "/r"},
			riskMerge{err: errBoom},
			merge.RiskRequest{Repo: "/r", Removal: merge.RemovalPlain},
			risk.Risk{},
			errBoom,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkRisk(t, tc) })
	}
}

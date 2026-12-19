package discard_test

import (
	"errors"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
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
	query       discard.RiskQuery
	source      riskMerge
	wantRequest merge.RiskRequest
	wantRisk    discard.Risk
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
			discard.RiskQuery{Repo: "/r", Worktree: "/w", Forced: true, DropBranch: "feat"},
			riskMerge{risk: merge.Risk{UncommittedFiles: 2, UnmergedCommits: 3}},
			merge.RiskRequest{Repo: "/r", Worktree: "/w", Removal: merge.RemovalForced, DropBranch: "feat"},
			discard.Risk{UncommittedFiles: 2, UnmergedCommits: 3},
			nil,
		},
		{
			"plain removal",
			discard.RiskQuery{Repo: "/r", Worktree: "/w"},
			riskMerge{},
			merge.RiskRequest{Repo: "/r", Worktree: "/w", Removal: merge.RemovalPlain},
			discard.Risk{},
			nil,
		},
		{
			"merge failure",
			discard.RiskQuery{Repo: "/r"},
			riskMerge{err: errBoom},
			merge.RiskRequest{Repo: "/r", Removal: merge.RemovalPlain},
			discard.Risk{},
			errBoom,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkRisk(t, tc) })
	}
}

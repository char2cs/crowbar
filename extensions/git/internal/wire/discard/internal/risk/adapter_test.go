package risk_test

import (
	"errors"
	"reflect"
	"testing"

	audit "github.com/char2cs/crowbar/extensions/git/internal/merge/audit"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/risk"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/discard"
)

type riskMerge struct {
	requests []audit.RiskRequest
	risk     audit.Risk
	err      error
}

func (m *riskMerge) WorkAtRisk(req audit.RiskRequest) (
	atRisk audit.Risk,
	err error,
) {
	m.requests = append(m.requests, req)
	return m.risk, m.err
}

type riskCase struct {
	name        string
	query       risk.Query
	source      riskMerge
	wantRequest audit.RiskRequest
	wantRisk    risk.Risk
	wantErr     error
}

func checkRisk(
	t *testing.T,
	tc riskCase,
) {
	t.Helper()
	source := tc.source
	deps := wire.NewDeps(wire.Ports{Merge: &source})
	got, err := deps.Risks.Assess(tc.query)
	if got != tc.wantRisk || !errors.Is(err, tc.wantErr) {
		t.Fatalf("assess = (%+v, %v), want (%+v, %v)", got, err, tc.wantRisk, tc.wantErr)
	}
	if !reflect.DeepEqual(source.requests, []audit.RiskRequest{tc.wantRequest}) {
		t.Fatalf("requests = %+v, want %+v", source.requests, tc.wantRequest)
	}
}

func TestRisksAssessThroughMergeWorkAtRisk(t *testing.T) {
	cases := []riskCase{
		{
			"forced removal",
			risk.Query{Repo: "/r", Worktree: "/w", Forced: true, DropBranch: "feat"},
			riskMerge{risk: audit.Risk{UncommittedFiles: 2, UnmergedCommits: 3}},
			audit.RiskRequest{Repo: "/r", Worktree: "/w", Removal: audit.RemovalForced, DropBranch: "feat"},
			risk.Risk{UncommittedFiles: 2, UnmergedCommits: 3},
			nil,
		},
		{
			"plain removal",
			risk.Query{Repo: "/r", Worktree: "/w"},
			riskMerge{},
			audit.RiskRequest{Repo: "/r", Worktree: "/w", Removal: audit.RemovalPlain},
			risk.Risk{},
			nil,
		},
		{
			"merge failure",
			risk.Query{Repo: "/r"},
			riskMerge{err: errBoom},
			audit.RiskRequest{Repo: "/r", Removal: audit.RemovalPlain},
			risk.Risk{},
			errBoom,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkRisk(t, tc) })
	}
}

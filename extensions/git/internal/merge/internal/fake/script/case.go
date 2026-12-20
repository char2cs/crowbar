package script

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/check"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/fixture"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/logger"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/plan"
)

type Case struct {
	Name      string
	Script    Script
	WantPend  bool
	WantErr   error
	WantMsg   string
	WantCalls []string
	WantWarn  string
}

func (tc Case) Run(t check.Reporter) {
	git := New(tc.Script)
	warnings := logger.New()
	service := merge.New(git, git, warnings)
	outcome, err := service.Merge(plan.Request{
		Strategy:    plan.StrategyMerge,
		ParentPath:  Dir,
		ChildBranch: fixture.FeatBranch,
	})
	requireFailure(t, err, tc)
	if outcome.ConflictsPending != tc.WantPend {
		t.Fatalf("conflicts pending = %v, want %v", outcome.ConflictsPending, tc.WantPend)
	}
	for _, call := range tc.WantCalls {
		if !slices.Contains(git.Calls(), call) {
			t.Fatalf("calls %v lack %q", git.Calls(), call)
		}
	}
	requireWarning(t, warnings, tc.WantWarn)
}

func requireFailure(
	t check.Reporter,
	err error,
	tc Case,
) {
	t.Helper()
	if tc.WantMsg == "" {
		if !check.SameError(err, tc.WantErr) {
			t.Fatalf("err = %v, want %v", err, tc.WantErr)
		}
		return
	}
	if !strings.Contains(fmt.Sprint(err), tc.WantMsg) {
		t.Fatalf("err = %v, want it to contain %q", err, tc.WantMsg)
	}
}

func requireWarning(
	t check.Reporter,
	warnings logger.Recorder,
	want string,
) {
	t.Helper()
	got := warnings.Messages()
	if want == "" {
		if len(got) != 0 {
			t.Fatalf("unexpected warnings: %v", got)
		}
		return
	}
	if len(got) != 1 || !strings.Contains(got[0], want) {
		t.Fatalf("warnings = %v, want one containing %q", got, want)
	}
}

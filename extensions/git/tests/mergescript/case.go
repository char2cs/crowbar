package mergescript

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
)

const fatalExit = 128

type Case struct {
	Name      string
	Script    Script
	WantPend  bool
	WantErr   error
	WantMsg   string
	WantCalls []string
	WantWarn  string
}

func (tc Case) Run(t assertion.Reporter) {
	git := NewScript(tc.Script)
	warnings := NewRecorder()
	service := merge.New(git, git, warnings)
	outcome, err := service.Merge(plan.Request{
		Strategy:    plan.StrategyMerge,
		ParentPath:  Dir,
		ChildBranch: FeatBranch,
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

func SameError(
	got error,
	want error,
) bool {
	if want == nil {
		return got == nil
	}
	return errors.Is(got, want)
}

func requireFailure(
	t assertion.Reporter,
	err error,
	tc Case,
) {
	t.Helper()
	if tc.WantMsg == "" {
		if !SameError(err, tc.WantErr) {
			t.Fatalf("err = %v, want %v", err, tc.WantErr)
		}
		return
	}
	if !strings.Contains(fmt.Sprint(err), tc.WantMsg) {
		t.Fatalf("err = %v, want it to contain %q", err, tc.WantMsg)
	}
}

func requireWarning(
	t assertion.Reporter,
	warnings Recorder,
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

func Boom() cli.Result {
	return cli.Result{ExitCode: 1, Stderr: "fatal: boom"}
}

func CannotAbort() cli.Result {
	return cli.Result{ExitCode: fatalExit, Stderr: "cannot abort"}
}

package join_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/mergedisk"
	"github.com/char2cs/crowbar/extensions/git/tests/mergescript"
)

type mergeCase struct {
	Name     string
	strategy plan.Strategy
	setup    func(f mergedisk.Fixture)
	pending  bool
	empty    bool
	WantErr  error
	verify   func(
		t *testing.T,
		f mergedisk.Fixture,
	)
}

func (tc mergeCase) Run(t *testing.T) {
	t.Helper()
	f := mergedisk.NewFixture(t, fake.NewRepo(t))
	if tc.setup != nil {
		tc.setup(f)
	}
	outcome, err := f.Service().Merge(plan.Request{
		Strategy:     tc.strategy,
		ParentPath:   f.Parent(),
		ParentBranch: mergescript.MainBranch,
		ChildPath:    f.Child(),
		ChildBranch:  mergescript.FeatBranch,
		Subject:      mergescript.SquashSubject,
	})
	if !mergescript.SameError(err, tc.WantErr) {
		t.Fatalf("err = %v, want %v", err, tc.WantErr)
	}
	if outcome.ConflictsPending != tc.pending {
		t.Fatalf("conflicts pending = %v, want %v", outcome.ConflictsPending, tc.pending)
	}
	landed := tc.WantErr == nil && !tc.pending
	if tc.empty && outcome.ParentTip != "" {
		t.Fatalf("parent tip = %q, want none", outcome.ParentTip)
	}
	if landed && !tc.empty {
		requireParentTip(t, f, outcome)
	}
	if tc.verify != nil {
		tc.verify(t, f)
	}
}

func requireParentTip(
	t *testing.T,
	f mergedisk.Fixture,
	outcome plan.Outcome,
) {
	t.Helper()
	if tip := f.In(f.Parent(), "rev-parse", "HEAD"); outcome.ParentTip != tip {
		t.Fatalf("parent tip = %q, want %q", outcome.ParentTip, tip)
	}
}

func diverge(f mergedisk.Fixture) {
	f.Commit(f.Parent(), "a.txt", "parent edit\n")
	f.Commit(f.Child(), "a.txt", "child edit\n")
}

func requireParentClean(
	t *testing.T,
	f mergedisk.Fixture,
) {
	t.Helper()
	f.RequireClean(f.Parent())
}

func TestMergeDefaultsToAMergeCommit(t *testing.T) {
	tc := mergeCase{
		Name:     "unknown strategy",
		strategy: plan.Strategy("other"),
		setup:    mergedisk.ChildWork,
		verify:   requireMergeCommit,
	}
	tc.Run(t)
}

func requireMergeCommit(
	t *testing.T,
	f mergedisk.Fixture,
) {
	t.Helper()
	if parents := strings.Fields(f.In(f.Parent(), "rev-list", "--parents", "-n1", "HEAD")); len(parents) != 3 {
		t.Fatalf("head is not a merge commit: %v", parents)
	}
	if !f.Exists(f.Parent(), "b.txt") {
		t.Fatal("b.txt missing from the parent")
	}
}

func detachParent(f mergedisk.Fixture) {
	f.In(f.Parent(), "checkout", "-q", "--detach")
	mergedisk.ChildWork(f)
}

func TestMergeCommit(t *testing.T) {
	cases := []mergeCase{
		{Name: "clean merge", strategy: plan.StrategyMerge, setup: mergedisk.ChildWork, verify: requireMergeCommit},
		{Name: "detached parent", strategy: plan.StrategyMerge, setup: detachParent, verify: requireMergeCommit},
		{Name: "conflict is aborted", strategy: plan.StrategyMerge, setup: diverge, pending: true, verify: requireParentClean},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Run)
	}
}

func divergeWithoutConflict(f mergedisk.Fixture) {
	f.Commit(f.Parent(), "c.txt", "c\n")
	f.Commit(f.Child(), "b.txt", "b\n")
}

func requireLinearHistory(
	t *testing.T,
	f mergedisk.Fixture,
) {
	t.Helper()
	if merges := f.In(f.Parent(), "rev-list", "--merges", "--count", "HEAD"); merges != "0" {
		t.Fatalf("merge commits = %s", merges)
	}
	if !f.Exists(f.Parent(), "b.txt") || !f.Exists(f.Parent(), "c.txt") {
		t.Fatal("parent lacks the rebased work")
	}
}

func requireChildAbortedClean(
	t *testing.T,
	f mergedisk.Fixture,
) {
	t.Helper()
	f.RequireClean(f.Child())
	if branch := f.In(f.Child(), "symbolic-ref", "--short", "HEAD"); branch != mergescript.FeatBranch {
		t.Fatalf("child on %q", branch)
	}
}

func TestMergeRebase(t *testing.T) {
	cases := []mergeCase{
		{Name: "rebase then fast-forward", strategy: plan.StrategyRebase, setup: divergeWithoutConflict, verify: requireLinearHistory},
		{Name: "conflict is aborted in the child", strategy: plan.StrategyRebase, setup: diverge, pending: true, verify: requireChildAbortedClean},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Run)
	}
}

func requireSquashCommit(
	t *testing.T,
	f mergedisk.Fixture,
) {
	t.Helper()
	if parents := strings.Fields(f.In(f.Parent(), "rev-list", "--parents", "-n1", "HEAD")); len(parents) != 2 {
		t.Fatalf("head is not a squash commit: %v", parents)
	}
	if subject := f.In(f.Parent(), "log", "-1", "--format=%s"); subject != mergescript.SquashSubject {
		t.Fatalf("subject = %q", subject)
	}
}

func TestMergeSquash(t *testing.T) {
	cases := []mergeCase{
		{Name: "clean squash", strategy: plan.StrategySquash, setup: mergedisk.ChildWork, verify: requireSquashCommit},
		{Name: "nothing to squash", strategy: plan.StrategySquash, empty: true, verify: requireParentClean},
		{Name: "conflict is aborted", strategy: plan.StrategySquash, setup: diverge, pending: true, verify: requireParentClean},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Run)
	}
}

func TestARebaseConflictingCommitByCommitCountsItsFiles(t *testing.T) {
	f := mergedisk.NewFixture(t, fake.NewRepo(t))
	f.Commit(f.Child(), "a.txt", "child edit\n")
	f.Commit(f.Child(), "a.txt", "a\n")
	f.Commit(f.Parent(), "a.txt", "parent edit\n")
	f.In(f.Parent(), "merge-tree", "--write-tree", mergescript.MainBranch, mergescript.FeatBranch)

	outcome, err := f.Service().Merge(plan.Request{
		Strategy:     plan.StrategyRebase,
		ParentPath:   f.Parent(),
		ParentBranch: mergescript.MainBranch,
		ChildPath:    f.Child(),
		ChildBranch:  mergescript.FeatBranch,
	})

	counted := outcome.ConflictsPending && outcome.ConflictFiles == 1
	if err != nil || !counted {
		t.Fatalf("outcome = %+v, %v; want one conflicting file", outcome, err)
	}
	f.RequireClean(f.Child())
}

func TestAConflictThatCannotBeUndoneSaysSo(t *testing.T) {
	git := mergescript.NewScript(mergescript.Script{
		Merge:    mergescript.Boom(),
		Marker:   "MERGE_HEAD",
		Unmerged: true,
		Abort:    mergescript.CannotAbort(),
	})

	outcome, err := merge.New(git, git, mergescript.NewRecorder()).Merge(plan.Request{
		Strategy:    plan.StrategyMerge,
		ParentPath:  mergescript.Dir,
		ChildBranch: mergescript.FeatBranch,
	})

	if err != nil || !outcome.Stuck {
		t.Fatalf("outcome = %+v, %v; want it stuck", outcome, err)
	}
}

type emptySquashStuck struct {
	mergescript.Git
}

func (g emptySquashStuck) Run(
	dir string,
	args ...string,
) (
	cli.Result,
	error,
) {
	switch args[0] {
	case "commit":
		return cli.Result{ExitCode: 1, Stdout: "nothing to commit, working tree clean"}, nil
	case "reset":
		return mergescript.CannotAbort(), nil
	}
	return g.Git.Run(dir, args...)
}

func TestAnEmptySquashThatCannotBeRestoredIsNotASuccess(t *testing.T) {
	git := emptySquashStuck{Git: mergescript.NewScript(mergescript.Script{})}

	_, err := merge.New(git, git, mergescript.NewRecorder()).Merge(plan.Request{
		Strategy:    plan.StrategySquash,
		ParentPath:  mergescript.Dir,
		ChildBranch: mergescript.FeatBranch,
	})

	if err == nil || !strings.Contains(err.Error(), "restoring the worktree") {
		t.Fatalf("err = %v, want the failed restore", err)
	}
}

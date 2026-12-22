package branchimport_test

import (
	"testing"

	intake "github.com/char2cs/crowbar/extensions/git/internal/provision/intake"
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
	fault "github.com/char2cs/crowbar/extensions/git/internal/worktree/fault"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func TestProvisioningLeasesAnOperationOnTheNewFolder(t *testing.T) {
	w := newWorld()
	key, err := w.service().Import(call(repoKey), intake.ImportRequest{Branch: feature})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	expectDeep(t, "order", w.order, []string{key + "=busy", key + "=ready"})
	expectDeep(t, "started", w.started, []started{
		{kind: "git.worktree-add", label: "Creating worktree", folder: key, thread: pending},
	})
	expectDeep(t, "saved state", w.states, []string{`{"kind":"provision","branch":"feat/x","sha":""}`})
	expect(t, "succeeded", w.succeeded, 1)
}

func TestProvisioningStoresTheCreatedPlacement(t *testing.T) {
	w := newWorld()
	key, err := w.service().Import(call(repoKey), intake.ImportRequest{Branch: "feat/deep/name"})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	expect(t, "path", deref(w.get(key).Spec.Path), pathOf("feat/deep/name"))
	expect(t, "title from", string(w.get(key).Spec.Style.TitleFrom), "thread")
}

func TestProvisioningSavesTheLocalTipOfAHeldBranchForRetry(t *testing.T) {
	w := newWorld()
	w.tips[feature] = "abc123"
	w.createErr[feature] = errBoom
	if _, err := w.service().Import(call(repoKey), intake.ImportRequest{Branch: feature}); err == nil {
		t.Fatal("import succeeded")
	}
	expectDeep(t, "saved state", w.states, []string{`{"kind":"provision","branch":"feat/x","sha":"abc123"}`})
}

func TestProvisioningFailsWhenTheLocalTipCannotBeResolved(t *testing.T) {
	w := newWorld()
	w.tipErr = errBoom
	_, err := w.service().Import(call(repoKey), intake.ImportRequest{Branch: feature})
	requireKind(t, err, problem.KindFailed)
	expect(t, "created", len(w.created), 0)
}

type failureCase struct {
	name        string
	cause       error
	holder      checkout.Holder
	wantReason  string
	wantActions []string
	wantKind    problem.ErrorKind
}

func (c failureCase) run(t *testing.T) {
	w := newWorld()
	w.createErr[feature] = c.cause
	w.holders[feature] = c.holder
	key := worktreeKey(feature)
	_, err := w.service().Import(call(repoKey), intake.ImportRequest{Branch: feature})
	requireKind(t, err, c.wantKind)
	stored := w.get(key)
	expect(t, "phase", stored.Spec.State.Phase, record.PhaseFailed)
	expect(t, "reason", stored.Spec.State.Detail, c.wantReason)
	expectDeep(t, "pushed actions", w.pushed(key), c.wantActions)
	expectDeep(t, "operation failures", w.failed, []string{c.wantReason})
}

func TestImportFailureShapesTheRow(t *testing.T) {
	cases := []failureCase{
		{
			name:        "an unexplained failure offers retry",
			cause:       errBoom,
			wantReason:  "boom",
			wantActions: []string{"git.retry"},
			wantKind:    problem.KindFailed,
		},
		{
			name:        "a branch that exists",
			cause:       &fault.BranchExistsError{Branch: feature, Cause: errBoom},
			wantReason:  "branch feat/x already exists",
			wantActions: []string{"git.retry"},
			wantKind:    problem.KindFailed,
		},
		{
			name:        "a missing grant",
			cause:       problem.Error{Kind: problem.KindNeedsApproval, Message: "process:git"},
			wantReason:  "needs approval",
			wantActions: []string{"git.retry"},
			wantKind:    problem.KindNeedsApproval,
		},
		{
			name:        "held by a checkout inside the Space",
			cause:       errBoom,
			holder:      checkout.Holder{Kind: checkout.HeldByExternal, Path: "/work/other"},
			wantReason:  "branch feat/x is checked out at /work/other",
			wantActions: []string{"git.detach"},
			wantKind:    problem.KindFailed,
		},
		{
			name:        "held by the main checkout",
			cause:       errBoom,
			holder:      checkout.Holder{Kind: checkout.HeldByHome, Path: repoPath},
			wantReason:  "branch feat/x is checked out at /work/app",
			wantActions: []string{"git.detach"},
			wantKind:    problem.KindFailed,
		},
		{
			name:       "held by a checkout outside the Space",
			cause:      errBoom,
			holder:     checkout.Holder{Kind: checkout.HeldByExternal, Path: "/home/u/other"},
			wantReason: "held outside this Space",
			wantKind:   problem.KindFailed,
		},
		{
			name:        "held by another Crowbar workspace",
			cause:       errBoom,
			holder:      checkout.Holder{Kind: checkout.HeldByManaged, Path: "/home/u/.crowbar/spaces/x"},
			wantReason:  "branch is checked out in another Crowbar workspace",
			wantActions: []string{"git.retry"},
			wantKind:    problem.KindFailed,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestImportRetryClearsTheRepairActions(t *testing.T) {
	w := newWorld()
	w.createErr[feature] = errBoom
	key := worktreeKey(feature)
	if _, err := w.service().Import(call(repoKey), intake.ImportRequest{Branch: feature}); err == nil {
		t.Fatal("first import succeeded")
	}
	delete(w.createErr, feature)
	if _, err := w.service().Import(call(repoKey), intake.ImportRequest{Branch: feature}); err != nil {
		t.Fatalf("retry: %v", err)
	}
	expect(t, "pushed actions", len(w.pushed(key)), 0)
	expect(t, "phase", w.get(key).Spec.State.Phase, record.PhaseReady)
}

func TestImportLocksAFailedHeldBranch(t *testing.T) {
	w := newWorld()
	w.createErr[feature] = errBoom
	w.holders[feature] = checkout.Holder{Kind: checkout.HeldByExternal, Path: "/home/u/other"}
	_, err := w.service().Import(call(repoKey), intake.ImportRequest{Branch: feature, Lock: true})
	requireKind(t, err, problem.KindFailed)
	expect(t, "locks", len(w.locks), 1)
	expect(t, "locked owner", w.locks[0].Owner, worktreeKey(feature))
}

func TestImportKeepsTheFailureWhenTheFailedRowCannotBeSaved(t *testing.T) {
	w := newWorld()
	w.createErr[feature] = errBoom
	w.upsertFailAt = map[string]bool{"failed": true}
	_, err := w.service().Import(call(repoKey), intake.ImportRequest{Branch: feature})
	requireKind(t, err, problem.KindFailed)
	expect(t, "warnings", len(w.warnings) > 0, true)
}

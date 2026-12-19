package branchimport_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

const feature = "feat/x"

func TestImportCreatesTheWorktreeForThePendingThread(t *testing.T) {
	w := newWorld()
	key, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: feature})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	expect(t, "key", key, worktreeKey(feature))
	stored := w.get(key)
	expect(t, "phase", stored.Spec.State.Phase, folder.PhaseReady)
	expect(t, "for-thread", deref(stored.Spec.ForThread), pending)
	expect(t, "parent", deref(stored.Spec.Parent), repoKey)
	expect(t, "path", deref(stored.Spec.Path), pathOf(feature))
	expect(t, "label", stored.Spec.Style.Label, feature)
	expectDeep(t, "creates", w.created, []created{{repo: repoPath, path: pathOf(feature), branch: feature}})
}

type refusalCase struct {
	name    string
	prepare func(*world)
	row     string
	pending string
	branch  string
	kind    problem.ErrorKind
}

func (c refusalCase) run(t *testing.T) {
	w := newWorld()
	if c.prepare != nil {
		c.prepare(w)
	}
	in := call(c.row)
	in.PendingThreadID = c.pending
	_, err := w.service().Import(in, provision.ImportRequest{Branch: c.branch})
	requireKind(t, err, c.kind)
	expect(t, "worktrees created", len(w.created), 0)
	expect(t, "operations started", len(w.started), 0)
}

func TestImportRefusesWhatCannotBeImported(t *testing.T) {
	cases := []refusalCase{
		{name: "the default branch", row: repoKey, pending: pending, branch: main, kind: problem.KindInvalid},
		{name: "a row outside any repository", row: "plain", pending: pending, branch: feature, kind: problem.KindInvalid},
		{name: "a held branch's row", row: heldKey, pending: pending, branch: feature, kind: problem.KindInvalid},
		{name: "no pending thread", row: repoKey, branch: feature, kind: problem.KindInvalid},
		{
			name:    "a branch another folder already holds",
			prepare: func(w *world) { w.place(feature, "repo:/work/app/wt:/elsewhere/x") },
			row:     repoKey,
			pending: pending,
			branch:  feature,
			kind:    problem.KindRefused,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type infraCase struct {
	name    string
	prepare func(*world)
}

func (c infraCase) run(t *testing.T) {
	w := newWorld()
	c.prepare(w)
	_, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: feature})
	if err == nil {
		t.Fatal("import succeeded")
	}
}

func TestImportReportsInfrastructureErrors(t *testing.T) {
	cases := []infraCase{
		{name: "the folder list", prepare: func(w *world) { w.listErr = errBoom }},
		{name: "the path allocation", prepare: func(w *world) { w.allocateErr = errBoom }},
		{name: "the operation", prepare: func(w *world) { w.startErr = errBoom }},
		{name: "the busy upsert", prepare: func(w *world) { w.upsertFailAt = map[string]bool{"busy": true} }},
		{name: "the ready upsert", prepare: func(w *world) { w.upsertFailAt = map[string]bool{"ready": true} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestImportIsIdempotentOnceReady(t *testing.T) {
	w := newWorld()
	first, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: feature})
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: feature})
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	expect(t, "second key", second, first)
	expect(t, "worktrees created", len(w.created), 1)
	expect(t, "operations started", len(w.started), 1)
}

func TestImportLocksWhenAsked(t *testing.T) {
	w := newWorld()
	key, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: feature, Lock: true})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	expect(t, "locks", len(w.locks), 1)
	expect(t, "locked owner", w.locks[0].Owner, key)
	expect(t, "locked folder", w.locks[0].ID, w.get(key).ID)
}

func TestImportLeavesTheBranchUnlockedByDefault(t *testing.T) {
	w := newWorld()
	if _, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: feature}); err != nil {
		t.Fatalf("import: %v", err)
	}
	expect(t, "locks", len(w.locks), 0)
}

func TestImportReturnsALockFailure(t *testing.T) {
	w := newWorld()
	w.lockErr = errBoom
	_, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: feature, Lock: true})
	if err == nil {
		t.Fatal("import succeeded")
	}
}

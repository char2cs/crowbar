package branchimport_test

import (
	"testing"

	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	heldKey   = "repo:/work/app/branch:feat/x"
	heldInOne = "/work/other"
)

func (w *world) hold(
	key string,
	state record.State,
) {
	w.place(feature, key)
	stored := w.folders[key]
	stored.Spec.State = state
	w.folders[key] = stored
}

type detachCase struct {
	name         string
	key          string
	holder       checkout.Holder
	wantDetached []string
}

func (c detachCase) run(t *testing.T) {
	w := newWorld()
	w.hold(c.key, record.State{Phase: record.PhaseFailed, Detail: "held"})
	w.holders[feature] = c.holder
	if _, err := w.service().Detach(call(c.key), ""); err != nil {
		t.Fatalf("detach: %v", err)
	}
	expectDeep(t, "detached", w.detached, c.wantDetached)
	expectDeep(t, "added", w.existing, []created{{repo: repoPath, path: pathOf(feature), branch: feature}})
	stored := w.get(c.key)
	expect(t, "phase", stored.Spec.State.Phase, record.PhaseReady)
	expect(t, "path", deref(stored.Spec.Path), pathOf(feature))
	expectDeep(t, "operations", w.started, []started{{kind: "git.worktree-add", label: "Creating worktree", folder: c.key}})
	expect(t, "succeeded", w.succeeded, 1)
	expect(t, "failed", len(w.failed), 0)
}

func TestDetachReadiesAFailedRowAtItsOwnPath(t *testing.T) {
	own := pathOf(feature) + ".own"
	w := newWorld()
	key := worktreeKey(feature)
	w.hold(key, record.State{Phase: record.PhaseFailed, Detail: "held"})
	stored := w.folders[key]
	stored.Spec.Path = &own
	w.folders[key] = stored
	w.holders[feature] = checkout.Holder{Kind: checkout.HeldByExternal, Path: heldInOne}

	if _, err := w.service().Detach(call(key), ""); err != nil {
		t.Fatalf("detach: %v", err)
	}

	expectDeep(t, "added", w.existing, []created{{repo: repoPath, path: own, branch: feature}})
	expect(t, "path", deref(w.get(key).Spec.Path), own)
	expectDeep(t, "allocated", w.allocated, []string(nil))
}

func TestDetachReleasesTheHolderAndProvisionsTheBranch(t *testing.T) {
	cases := []detachCase{
		{
			name:         "a branch held inside the Space",
			key:          heldKey,
			holder:       checkout.Holder{Kind: checkout.HeldByExternal, Path: heldInOne},
			wantDetached: []string{heldInOne},
		},
		{
			name:         "the main checkout",
			key:          heldKey,
			holder:       checkout.Holder{Kind: checkout.HeldByHome, Path: repoPath},
			wantDetached: []string{repoPath},
		},
		{name: "a holder that left meanwhile", key: heldKey},
		{
			name:         "a failed import's worktree row",
			key:          worktreeKey(feature),
			holder:       checkout.Holder{Kind: checkout.HeldByExternal, Path: heldInOne},
			wantDetached: []string{heldInOne},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type detachRefusal struct {
	name       string
	row        string
	holder     checkout.Holder
	wantReason string
	wantKind   problem.ErrorKind
}

func (c detachRefusal) run(t *testing.T) {
	w := newWorld()
	w.hold(heldKey, record.State{Phase: record.PhaseFailed})
	w.holders[feature] = c.holder
	_, err := w.service().Detach(call(c.row), "")
	message := requireKind(t, err, c.wantKind)
	expect(t, "reason", message, c.wantReason)
	expect(t, "detached", len(w.detached), 0)
	expect(t, "added", len(w.existing), 0)
}

func TestDetachRefusesWhatItMustNotTouch(t *testing.T) {
	cases := []detachRefusal{
		{
			name:       "a holder outside the Space",
			row:        heldKey,
			holder:     checkout.Holder{Kind: checkout.HeldByExternal, Path: "/home/u/other"},
			wantReason: "held outside this Space, at /home/u/other",
			wantKind:   problem.KindFailed,
		},
		{
			name:       "a holder under the Crowbar home",
			row:        heldKey,
			holder:     checkout.Holder{Kind: checkout.HeldByManaged, Path: "/work/.crowbar/x"},
			wantReason: "branch is checked out in another Crowbar workspace",
			wantKind:   problem.KindFailed,
		},
		{name: "a repo row", row: repoKey, wantReason: "this row has no held branch", wantKind: problem.KindInvalid},
		{name: "a user folder", row: "plain", wantReason: "this row has no held branch", wantKind: problem.KindInvalid},
		{
			name:       "a row that is gone",
			row:        "repo:/work/app/branch:gone",
			wantReason: "no folder repo:/work/app/branch:gone",
			wantKind:   problem.KindNotFound,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type detachInfra struct {
	name       string
	prepare    func(*world)
	wantFailed int
}

func (c detachInfra) run(t *testing.T) {
	w := newWorld()
	w.hold(heldKey, record.State{Phase: record.PhaseFailed})
	w.holders[feature] = checkout.Holder{Kind: checkout.HeldByExternal, Path: heldInOne}
	c.prepare(w)
	if _, err := w.service().Detach(call(heldKey), ""); err == nil {
		t.Fatal("detach succeeded")
	}
	expect(t, "row ready", w.get(heldKey).Spec.State.Phase == record.PhaseReady, false)
	expect(t, "succeeded", w.succeeded, 0)
	expect(t, "failed", len(w.failed), c.wantFailed)
}

func TestDetachReportsInfrastructureErrors(t *testing.T) {
	cases := []detachInfra{
		{name: "the folder list", prepare: func(w *world) { w.listErr = errBoom }},
		{name: "the detach", prepare: func(w *world) { w.detachErr = errBoom }},
		{name: "the worktree add", prepare: func(w *world) { w.existingErr = errBoom }, wantFailed: 1},
		{name: "the path allocation", prepare: func(w *world) { w.allocateErr = errBoom }, wantFailed: 1},
		{name: "the ready upsert", prepare: func(w *world) { w.upsertFailAt = map[string]bool{"ready": true} }, wantFailed: 1},
		{name: "the operation", prepare: func(w *world) { w.startErr = errBoom }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestDetachFollowsTheBranchARenamedRowIsOnNow(t *testing.T) {
	own := pathOf(feature) + ".own"
	w := newWorld()
	key := "repo:/work/app/branch:feat/old"
	w.hold(key, record.State{Phase: record.PhaseFailed, Detail: "held"})
	stored := w.folders[key]
	stored.Spec.Path = &own
	w.folders[key] = stored
	w.holders["feat/old"] = checkout.Holder{Kind: checkout.HeldByExternal, Path: "/work/old-holder"}
	w.holders[feature] = checkout.Holder{Kind: checkout.HeldByExternal, Path: heldInOne}

	if _, err := w.service().Detach(call(key), ""); err != nil {
		t.Fatalf("detach: %v", err)
	}

	expectDeep(t, "detached", w.detached, []string{heldInOne})
	expectDeep(t, "added", w.existing, []created{{repo: repoPath, path: own, branch: feature}})
}

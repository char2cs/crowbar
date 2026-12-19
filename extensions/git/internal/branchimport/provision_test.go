package branchimport_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

func TestProvisioningLeasesAnOperationOnTheNewFolder(t *testing.T) {
	w := newWorld()
	key, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: feature})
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
	key, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: "feat/deep/name"})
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
	if _, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: feature}); err == nil {
		t.Fatal("import succeeded")
	}
	expectDeep(t, "saved state", w.states, []string{`{"kind":"provision","branch":"feat/x","sha":"abc123"}`})
}

func TestProvisioningFailsWhenTheLocalTipCannotBeResolved(t *testing.T) {
	w := newWorld()
	w.tipErr = errBoom
	_, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: feature})
	requireKind(t, err, problem.KindFailed)
	expect(t, "created", len(w.created), 0)
}

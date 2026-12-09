package branchimport_test

import (
	"testing"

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
	expectDeep(t, "saved state", w.states, []string{`{"branch":"feat/x","sha":""}`})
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

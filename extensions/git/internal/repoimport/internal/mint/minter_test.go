package mint_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/rig"
)

type createCase struct {
	name  string
	given string
	path  string
	label string
}

func (c createCase) run(t *testing.T) {
	w := rig.NewWorld()
	w.Tops["/work/app/src"] = rig.RepoPath
	key, err := w.Adder().Add(locale.Request{Space: rig.Space, Path: c.path, Name: c.given})
	if err != nil || key != rig.RepoKey {
		t.Fatalf("key = %q, err = %v", key, err)
	}
	spec := w.Get(rig.RepoKey).Spec
	if spec.Style.Label != c.label || *spec.Path != rig.RepoPath {
		t.Fatalf("spec = %+v", spec)
	}
	if spec.Style.Font != record.FontMono {
		t.Fatalf("font = %q", spec.Style.Font)
	}
	if spec.ForThread == nil || *spec.ForThread != "thread-1" {
		t.Fatalf("for-thread = %v", spec.ForThread)
	}
	if len(w.Threads) != 1 {
		t.Fatalf("threads = %v", w.Threads)
	}
	reconciledRepo := len(w.Reconciled) == 1 && w.Reconciled[0] == rig.Space && w.ReconciledKeys[0] == rig.RepoKey
	if !reconciledRepo {
		t.Fatalf("reconciled = %v %v", w.Reconciled, w.ReconciledKeys)
	}
}

func TestAddCreatesTheRepoFolder(t *testing.T) {
	tests := []createCase{
		{name: "named", given: "  My App ", path: rig.RepoPath, label: "My App"},
		{name: "unnamed", given: "", path: rig.RepoPath, label: "app"},
		{name: "from a subdirectory", given: "", path: "/work/app/src", label: "app"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestAddRefusesARepoOfAnotherSpace(t *testing.T) {
	w := rig.NewWorld()
	w.Spaces = append(w.Spaces, locale.Space{ID: "space-2", Name: "Other", Root: "/work"})
	_, _ = w.Upsert("space-2", record.Spec{Key: rig.RepoKey}, 0)
	_, err := w.Add(rig.RepoPath)
	rig.RequireRefusal(t, err, "this repository is already added in the Space “Other”")
	if len(w.Keys()) != 0 || len(w.Threads) != 0 {
		t.Fatalf("keys = %v threads = %v", w.Keys(), w.Threads)
	}
}

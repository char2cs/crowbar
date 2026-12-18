package repoimport_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
)

type createCase struct {
	name  string
	given string
	path  string
	label string
}

func (c createCase) run(t *testing.T) {
	w := newWorld()
	w.tops["/work/app/src"] = repoPath
	key, err := w.service().Add(repoimport.Request{Space: space, Path: c.path, Name: c.given})
	if err != nil || key != repoKey {
		t.Fatalf("key = %q, err = %v", key, err)
	}
	spec := w.get(repoKey).Spec
	if spec.Style.Label != c.label || *spec.Path != repoPath {
		t.Fatalf("spec = %+v", spec)
	}
	if spec.Style.Font != record.FontMono {
		t.Fatalf("font = %q", spec.Style.Font)
	}
	if spec.ForThread == nil || *spec.ForThread != "thread-1" {
		t.Fatalf("for-thread = %v", spec.ForThread)
	}
	if len(w.threads) != 1 {
		t.Fatalf("threads = %v", w.threads)
	}
	reconciledRepo := len(w.reconciled) == 1 && w.reconciled[0] == space && w.reconciledKeys[0] == repoKey
	if !reconciledRepo {
		t.Fatalf("reconciled = %v %v", w.reconciled, w.reconciledKeys)
	}
}

func TestAddCreatesTheRepoFolder(t *testing.T) {
	tests := []createCase{
		{name: "named", given: "  My App ", path: repoPath, label: "My App"},
		{name: "unnamed", given: "", path: repoPath, label: "app"},
		{name: "from a subdirectory", given: "", path: "/work/app/src", label: "app"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestAddRefusesARepoOfAnotherSpace(t *testing.T) {
	w := newWorld()
	w.spaces = append(w.spaces, repoimport.Space{ID: "space-2", Name: "Other", Root: "/work"})
	_, _ = w.Upsert("space-2", record.Spec{Key: repoKey}, 0)
	_, err := w.add(repoPath)
	requireRefusal(t, err, "this repository is already added in the Space “Other”")
	if len(w.keys()) != 0 || len(w.threads) != 0 {
		t.Fatalf("keys = %v threads = %v", w.keys(), w.threads)
	}
}

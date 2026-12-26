package rename_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/importworld"
)

type renameCase struct {
	name   string
	to     string
	label  string
	reason string
}

func (c renameCase) run(t *testing.T) {
	w := importworld.NewWorld()
	w.Repo(t, "")
	err := newRenamer(w).Rename(importworld.Space, importworld.RepoKey, c.to)
	if c.reason != "" {
		RequireRefusal(t, err, c.reason)
	}
	if c.reason == "" && err != nil {
		t.Fatalf("err = %v", err)
	}
	if got := w.Get(importworld.RepoKey).Spec.Style.Label; got != c.label {
		t.Fatalf("label = %q, want %q", got, c.label)
	}
}

func TestRename(t *testing.T) {
	tests := []renameCase{
		{name: "renames the repo folder", to: " Shop ", label: "Shop"},
		{name: "refuses an empty name", to: "  ", label: "app", reason: "a repository needs a name"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestRenameKeepsTheRestOfTheStyle(t *testing.T) {
	w := importworld.NewWorld()
	w.Files["/work/app/logo.png"] = []byte("png")
	w.Repo(t, "")
	if err := newRenamer(w).Rename(importworld.Space, importworld.RepoKey, "Shop"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	spec := w.Get(importworld.RepoKey).Spec
	if spec.Style.Icon != "image:1" || spec.Style.Label != "Shop" {
		t.Fatalf("spec = %+v", spec)
	}
	if spec.ForThread == nil {
		t.Fatalf("spec = %+v", spec)
	}
}

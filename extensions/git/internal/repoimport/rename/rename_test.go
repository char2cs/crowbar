package rename_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/fixture/rootfix"
)

type renameCase struct {
	name   string
	to     string
	label  string
	reason string
}

func (c renameCase) run(t *testing.T) {
	w := rootfix.NewWorld()
	w.Repo(t, "")
	err := w.Service().Rename(rootfix.Space, rootfix.RepoKey, c.to)
	if c.reason != "" {
		rootfix.RequireRefusal(t, err, c.reason)
	}
	if c.reason == "" && err != nil {
		t.Fatalf("err = %v", err)
	}
	if got := w.Get(rootfix.RepoKey).Spec.Style.Label; got != c.label {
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
	w := rootfix.NewWorld()
	w.Files["/work/app/logo.png"] = []byte("png")
	w.Repo(t, "")
	if err := w.Service().Rename(rootfix.Space, rootfix.RepoKey, "Shop"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	spec := w.Get(rootfix.RepoKey).Spec
	if spec.Style.Icon != "image:1" || spec.Style.Label != "Shop" {
		t.Fatalf("spec = %+v", spec)
	}
	if spec.ForThread == nil {
		t.Fatalf("spec = %+v", spec)
	}
}

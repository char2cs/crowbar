package rename_test

import (
	"testing"
)

type renameCase struct {
	name   string
	to     string
	label  string
	reason string
}

func (c renameCase) run(t *testing.T) {
	w := NewWorld()
	w.Repo(t, "")
	err := w.Renamer().Rename(Space, RepoKey, c.to)
	if c.reason != "" {
		RequireRefusal(t, err, c.reason)
	}
	if c.reason == "" && err != nil {
		t.Fatalf("err = %v", err)
	}
	if got := w.Get(RepoKey).Spec.Style.Label; got != c.label {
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
	w := NewWorld()
	w.Files["/work/app/logo.png"] = []byte("png")
	w.Repo(t, "")
	if err := w.Renamer().Rename(Space, RepoKey, "Shop"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	spec := w.Get(RepoKey).Spec
	if spec.Style.Icon != "image:1" || spec.Style.Label != "Shop" {
		t.Fatalf("spec = %+v", spec)
	}
	if spec.ForThread == nil {
		t.Fatalf("spec = %+v", spec)
	}
}

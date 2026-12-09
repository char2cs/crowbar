package repoimport_test

import "testing"

type renameCase struct {
	name   string
	to     string
	label  string
	reason string
}

func (c renameCase) run(t *testing.T) {
	w := newWorld()
	w.repo(t, "")
	err := w.service().Rename(space, repoKey, c.to)
	if c.reason != "" {
		requireRefusal(t, err, c.reason)
	}
	if c.reason == "" && err != nil {
		t.Fatalf("err = %v", err)
	}
	if got := w.get(repoKey).Spec.Style.Label; got != c.label {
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
	w := newWorld()
	w.files["/work/app/logo.png"] = []byte("png")
	w.repo(t, "")
	if err := w.service().Rename(space, repoKey, "Shop"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	spec := w.get(repoKey).Spec
	if spec.Style.Icon != "image:1" || spec.Style.Label != "Shop" {
		t.Fatalf("spec = %+v", spec)
	}
	if spec.ForThread == nil {
		t.Fatalf("spec = %+v", spec)
	}
}

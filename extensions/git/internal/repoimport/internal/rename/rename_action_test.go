package rename_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/tests/importworld"
)

type renameActionCase struct {
	name   string
	key    string
	values string
	label  string
	kind   problem.ErrorKind
}

func (c renameActionCase) run(t *testing.T) {
	w := importworld.NewWorld()
	w.Repo(t, "")
	err := w.Invoke(t, "git.rename", invocation.Call{FolderKey: c.key}, c.values)
	if c.kind != "" {
		importworld.RequireGuestKind(t, err, c.kind)
		return
	}
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got := w.Get(importworld.RepoKey).Spec.Style.Label; got != c.label {
		t.Fatalf("label = %q, want %q", got, c.label)
	}
}

func TestRenameAction(t *testing.T) {
	tests := []renameActionCase{
		{name: "renames the repo", key: importworld.RepoKey, values: `{"name":"Shop"}`, label: "Shop"},
		{name: "refuses an empty name", key: importworld.RepoKey, values: `{"name":" "}`, kind: problem.KindRefused},
		{name: "refuses a folder that is no repo", key: "repo:/work/app/wt:/x", values: `{"name":"Shop"}`, kind: problem.KindRefused},
		{name: "refuses malformed values", key: importworld.RepoKey, values: `[`, kind: problem.KindInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

package repoimport_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type renameActionCase struct {
	name   string
	key    string
	values string
	label  string
	kind   guest.ErrorKind
}

func (c renameActionCase) run(t *testing.T) {
	w := newWorld()
	w.repo(t, "")
	err := w.invoke(t, "git.rename", guest.Call{FolderKey: c.key}, c.values)
	if c.kind != "" {
		requireGuestKind(t, err, c.kind)
		return
	}
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got := w.get(repoKey).Spec.Style.Label; got != c.label {
		t.Fatalf("label = %q, want %q", got, c.label)
	}
}

func TestRenameAction(t *testing.T) {
	tests := []renameActionCase{
		{name: "renames the repo", key: repoKey, values: `{"name":"Shop"}`, label: "Shop"},
		{name: "refuses an empty name", key: repoKey, values: `{"name":" "}`, kind: guest.KindRefused},
		{name: "refuses a folder that is no repo", key: "repo:/work/app/wt:/x", values: `{"name":"Shop"}`, kind: guest.KindRefused},
		{name: "refuses malformed values", key: repoKey, values: `[`, kind: guest.KindInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

package adopt_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/tests/importworld"
)

type addActionCase struct {
	name   string
	values string
	label  string
	kind   problem.ErrorKind
}

func (c addActionCase) run(t *testing.T) {
	w := importworld.NewWorld()
	err := w.Invoke(t, "git.add-repo", invocation.Call{}, c.values)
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

func TestAddAction(t *testing.T) {
	tests := []addActionCase{
		{name: "imports the directory under its name", values: `{"path":"/work/app","name":"Shop"}`, label: "Shop"},
		{name: "names it after the directory without a name", values: `{"path":"/work/app"}`, label: "app"},
		{name: "refuses a directory that is no repository", values: `{"path":"/work/plain","name":""}`, kind: problem.KindRefused},
		{name: "refuses malformed values", values: `{"path":`, kind: problem.KindInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

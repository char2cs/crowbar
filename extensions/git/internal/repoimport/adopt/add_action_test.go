package adopt_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/fixture/adoptfix"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/fixture/rootfix"
)

type addActionCase struct {
	name   string
	values string
	label  string
	kind   problem.ErrorKind
}

func (c addActionCase) run(t *testing.T) {
	w := rootfix.NewWorld()
	err := w.Invoke(t, "git.add-repo", invocation.Call{}, c.values)
	if c.kind != "" {
		adoptfix.RequireGuestKind(t, err, c.kind)
		return
	}
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got := w.Get(rootfix.RepoKey).Spec.Style.Label; got != c.label {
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

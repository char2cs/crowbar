package repoimport_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type addActionCase struct {
	name   string
	values string
	label  string
	kind   guest.ErrorKind
}

func (c addActionCase) run(t *testing.T) {
	w := newWorld()
	err := w.invoke(t, "git.add-repo", guest.Call{}, c.values)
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

func TestAddAction(t *testing.T) {
	tests := []addActionCase{
		{name: "imports the directory under its name", values: `{"path":"/work/app","name":"Shop"}`, label: "Shop"},
		{name: "names it after the directory without a name", values: `{"path":"/work/app"}`, label: "app"},
		{name: "refuses a directory that is no repository", values: `{"path":"/work/plain","name":""}`, kind: guest.KindRefused},
		{name: "refuses malformed values", values: `{"path":`, kind: guest.KindInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func requireGuestKind(
	t *testing.T,
	err error,
	kind guest.ErrorKind,
) {
	t.Helper()
	if err == nil || guest.AsError(err).Kind != kind {
		t.Fatalf("err = %v, want kind %q", err, kind)
	}
}

package swap_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/fixture/adoptfix"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/fixture/rootfix"
)

type changeIconActionCase struct {
	name   string
	values string
	icon   string
	kind   problem.ErrorKind
}

func (c changeIconActionCase) run(t *testing.T) {
	w := rootfix.NewWorld()
	w.Repo(t, "")
	err := w.Invoke(t, "git.change-icon", invocation.Call{FolderKey: rootfix.RepoKey}, c.values)
	if c.kind != "" {
		adoptfix.RequireGuestKind(t, err, c.kind)
		return
	}
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got := w.Get(rootfix.RepoKey).Spec.Style.Icon; got != c.icon {
		t.Fatalf("icon = %q, want %q", got, c.icon)
	}
}

func TestChangeIconAction(t *testing.T) {
	tests := []changeIconActionCase{
		{name: "sets an emoji", values: `{"icon":"🚀"}`, icon: "🚀"},
		{name: "clears to the letter tile", values: `{"icon":""}`, icon: ""},
		{name: "stores an uploaded image sent as base64", values: `{"image":"cG5n"}`, icon: "image:1"},
		{name: "refuses the forge avatar when none is found", values: `{"source":"forge"}`, kind: problem.KindRefused},
		{name: "refuses no choice", values: `{}`, kind: problem.KindRefused},
		{name: "refuses two choices", values: `{"icon":"x","source":"forge"}`, kind: problem.KindRefused},
		{name: "refuses malformed values", values: `{"image":1}`, kind: problem.KindInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

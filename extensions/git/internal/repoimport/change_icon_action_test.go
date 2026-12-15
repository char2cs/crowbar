package repoimport_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type changeIconActionCase struct {
	name   string
	values string
	icon   string
	kind   guest.ErrorKind
}

func (c changeIconActionCase) run(t *testing.T) {
	w := newWorld()
	w.repo(t, "")
	err := w.invoke(t, "git.change-icon", guest.Call{FolderKey: repoKey}, c.values)
	if c.kind != "" {
		requireGuestKind(t, err, c.kind)
		return
	}
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got := w.get(repoKey).Spec.Style.Icon; got != c.icon {
		t.Fatalf("icon = %q, want %q", got, c.icon)
	}
}

func TestChangeIconAction(t *testing.T) {
	tests := []changeIconActionCase{
		{name: "sets an emoji", values: `{"icon":"🚀"}`, icon: "🚀"},
		{name: "clears to the letter tile", values: `{"icon":""}`, icon: ""},
		{name: "stores an uploaded image sent as base64", values: `{"image":"cG5n"}`, icon: "image:1"},
		{name: "refuses the forge avatar when none is found", values: `{"source":"forge"}`, kind: guest.KindRefused},
		{name: "refuses no choice", values: `{}`, kind: guest.KindRefused},
		{name: "refuses two choices", values: `{"icon":"x","source":"forge"}`, kind: guest.KindRefused},
		{name: "refuses malformed values", values: `{"image":1}`, kind: guest.KindInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

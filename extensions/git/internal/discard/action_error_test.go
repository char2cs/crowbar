package discard_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type actionErrorCase struct {
	name  string
	id    string
	key   string
	setup func(*world)
	kind  guest.ErrorKind
	text  string
}

func (tc actionErrorCase) run(t *testing.T) {
	w := newWorld()
	tc.setup(w)
	_, err := invoke(t, w, tc.id, guest.Call{FolderKey: tc.key}, `{}`)
	requireKind(t, err, tc.kind)
	if message := guest.AsError(err).Message; !strings.HasPrefix(message, tc.text) {
		t.Fatalf("message = %q, want prefix %q", message, tc.text)
	}
}

func TestActionErrorsReachTheEngineAsGuestKinds(t *testing.T) {
	cases := []actionErrorCase{
		{
			name:  "work at risk carries the reason and the counts",
			id:    discard.ActionDiscard,
			key:   aKey,
			setup: atRisk,
			kind:  guest.KindRefused,
			text:  "work-at-risk 2 uncommitted files · 1 unmerged commit",
		},
		{
			name:  "a working chat",
			id:    discard.ActionDiscard,
			key:   aKey,
			setup: func(w *world) { w.seed(bKey, discard.Thread{ID: "t", Running: true}) },
			kind:  guest.KindRefused,
			text:  "a chat in here",
		},
		{
			name:  "a busy folder",
			id:    discard.ActionDiscard,
			key:   aKey,
			setup: func(w *world) { w.edit(bKey, func(folder *discard.Folder) { folder.Busy = true }) },
			kind:  guest.KindRefused,
			text:  "Something in here is busy",
		},
		{
			name:  "a missing row",
			id:    discard.ActionFolderLabel,
			key:   "wt:none",
			setup: nothing,
			kind:  guest.KindNotFound,
			text:  "discard: no such row",
		},
		{
			name:  "any other failure",
			id:    discard.ActionDiscard,
			key:   aKey,
			setup: func(w *world) { w.failures["folders.list"] = errBoom },
			kind:  guest.KindFailed,
			text:  "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

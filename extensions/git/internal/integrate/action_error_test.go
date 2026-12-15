package integrate_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type actionErrorCase struct {
	name  string
	id    string
	key   string
	setup func(*world)
	kind  guest.ErrorKind
}

func (tc actionErrorCase) run(t *testing.T) {
	w := newWorld()
	if tc.setup != nil {
		tc.setup(w)
	}
	_, err := invoke(t, w, tc.id, guest.Call{FolderKey: tc.key}, `{}`)
	requireKind(t, err, tc.kind)
}

func TestActionErrorsReachTheEngineAsGuestKinds(t *testing.T) {
	cases := []actionErrorCase{
		{name: "a refusal", id: "git.merge", key: repoKey, kind: guest.KindRefused},
		{
			name:  "a busy folder",
			id:    "git.merge",
			key:   cKey,
			setup: func(w *world) { w.edit(cKey, func(folder *integrate.Folder) { folder.Busy = true }) },
			kind:  guest.KindRefused,
		},
		{
			name:  "an unknown strategy",
			id:    "git.set-merge-strategy",
			key:   cKey,
			setup: func(w *world) { w.faults["set-strategy"] = lock.InvalidStrategyError{Value: "x"} },
			kind:  guest.KindInvalid,
		},
		{name: "any other failure", id: "git.merge", key: cKey, setup: fault("merge"), kind: guest.KindFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

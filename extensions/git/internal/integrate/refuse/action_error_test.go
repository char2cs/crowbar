package refuse_test

import (
	"testing"

	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
)

type actionErrorCase struct {
	name  string
	id    string
	key   string
	setup func(*World)
	Kind  problem.ErrorKind
}

func (tc actionErrorCase) run(t *testing.T) {
	w := NewWorld()
	if tc.setup != nil {
		tc.setup(w)
	}
	_, err := Invoke(t, w, tc.id, invocation.Call{FolderKey: tc.key}, `{}`)
	RequireKind(t, err, tc.Kind)
}

func TestActionErrorsReachTheEngineAsGuestKinds(t *testing.T) {
	cases := []actionErrorCase{
		{name: "a refusal", id: "git.merge", key: RepoKey, Kind: problem.KindRefused},
		{
			name:  "a busy folder",
			id:    "git.merge",
			key:   CKey,
			setup: func(w *World) { w.Edit(CKey, func(folder *kind.Folder) { folder.Busy = true }) },
			Kind:  problem.KindRefused,
		},
		{
			name:  "an unknown strategy",
			id:    "git.set-merge-strategy",
			key:   CKey,
			setup: func(w *World) { w.Fail("set-strategy", veto.InvalidStrategyError{Value: "x"}) },
			Kind:  problem.KindInvalid,
		},
		{name: "any other failure", id: "git.merge", key: CKey, setup: Fault("merge"), Kind: problem.KindFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

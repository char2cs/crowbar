package refuse_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

type actionErrorCase struct {
	name  string
	id    string
	key   string
	setup func(*rootfix.World)
	Kind  problem.ErrorKind
}

func (tc actionErrorCase) run(t *testing.T) {
	w := rootfix.NewWorld()
	if tc.setup != nil {
		tc.setup(w)
	}
	_, err := rootfix.Invoke(t, w, tc.id, invocation.Call{FolderKey: tc.key}, `{}`)
	rootfix.RequireKind(t, err, tc.Kind)
}

func TestActionErrorsReachTheEngineAsGuestKinds(t *testing.T) {
	cases := []actionErrorCase{
		{name: "a refusal", id: "git.merge", key: rootfix.RepoKey, Kind: problem.KindRefused},
		{
			name:  "a busy folder",
			id:    "git.merge",
			key:   rootfix.CKey,
			setup: func(w *rootfix.World) { w.Edit(rootfix.CKey, func(folder *kind.Folder) { folder.Busy = true }) },
			Kind:  problem.KindRefused,
		},
		{
			name:  "an unknown strategy",
			id:    "git.set-merge-strategy",
			key:   rootfix.CKey,
			setup: func(w *rootfix.World) { w.Faults["set-strategy"] = veto.InvalidStrategyError{Value: "x"} },
			Kind:  problem.KindInvalid,
		},
		{name: "any other failure", id: "git.merge", key: rootfix.CKey, setup: rootfix.Fault("merge"), Kind: problem.KindFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

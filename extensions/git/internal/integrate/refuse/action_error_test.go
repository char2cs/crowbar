package refuse_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/integration"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

type actionErrorCase struct {
	name  string
	id    string
	key   string
	setup func(*integration.World)
	Kind  problem.ErrorKind
}

func (tc actionErrorCase) run(t *testing.T) {
	w := integration.NewWorld()
	if tc.setup != nil {
		tc.setup(w)
	}
	_, err := integration.Invoke(t, w, tc.id, invocation.Call{FolderKey: tc.key}, `{}`)
	integration.RequireKind(t, err, tc.Kind)
}

func TestActionErrorsReachTheEngineAsGuestKinds(t *testing.T) {
	cases := []actionErrorCase{
		{name: "a refusal", id: "git.merge", key: integration.RepoKey, Kind: problem.KindRefused},
		{
			name:  "a busy folder",
			id:    "git.merge",
			key:   integration.CKey,
			setup: func(w *integration.World) { w.Edit(integration.CKey, func(folder *kind.Folder) { folder.Busy = true }) },
			Kind:  problem.KindRefused,
		},
		{
			name:  "an unknown strategy",
			id:    "git.set-merge-strategy",
			key:   integration.CKey,
			setup: func(w *integration.World) { w.Fail("set-strategy", veto.InvalidStrategyError{Value: "x"}) },
			Kind:  problem.KindInvalid,
		},
		{name: "any other failure", id: "git.merge", key: integration.CKey, setup: integration.Fault("merge"), Kind: problem.KindFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestAGitFailureReachesThePageInGitsOwnWords(t *testing.T) {
	w := integration.NewWorld()
	w.Script("/w/c", "", "diff", "--cached", "--no-renames", "--diff-filter=D", "--name-only", "-z")
	w.Fail("commit", &cli.GitError{Op: "commit", ExitCode: 1, Message: "hook says no\nhint: try again\nsecond line"})
	_, err := integration.Invoke(t, w, "git.commit", invocation.Call{FolderKey: integration.CKey}, `{"message":"m"}`)
	integration.RequireKind(t, err, problem.KindFailed)
	if want := "failed: hook says no\nsecond line"; err.Error() != want {
		t.Fatalf("error = %q, want %q", err, want)
	}
}

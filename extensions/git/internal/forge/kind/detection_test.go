package kind_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/tests/double"
)

type cachedCase struct {
	name        string
	setup       func(r *double.Rig)
	elapsed     time.Duration
	wantRemotes int
	wantAuths   int
}

func (tc cachedCase) run(t *testing.T) {
	r := double.NewRig()
	tc.setup(r)
	r.Forge.Capability(double.Repo)
	r.Clock.Advance(tc.elapsed)
	r.Forge.Capability(double.Repo)
	expect.Equal(t, r.Exec.Count(double.RemoteCall), tc.wantRemotes)
	expect.Equal(t, r.Exec.Count(double.GhAuthCall), tc.wantAuths)
}

func signedOut(r *double.Rig) {
	r.Exec.Ok(double.RemoteCall, double.GithubURL)
	r.Exec.Exit(double.GhAuthCall, "")
}

func TestDetectionIsCachedLongerWhenItFoundSomething(t *testing.T) {
	signedIn := func(r *double.Rig) { r.GithubSignedIn() }
	noRemote := func(r *double.Rig) { r.Exec.Exit(double.RemoteCall, "") }
	cases := []cachedCase{
		{"signed in within five minutes", signedIn, 5*time.Minute - time.Second, 1, 1},
		{"signed in after five minutes", signedIn, 5 * time.Minute, 2, 2},
		{"signed out within a minute", signedOut, time.Minute - time.Second, 1, 1},
		{"signed out after a minute", signedOut, time.Minute, 1, 2},
		{"no remote within a minute", noRemote, time.Minute - time.Second, 1, 0},
		{"no remote after a minute", noRemote, time.Minute, 2, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestSigningInIsCheckedOnceForEveryCheckout(t *testing.T) {
	r := double.NewRig()
	r.GithubSignedIn()
	r.Forge.Capability("/repo/one")
	r.Forge.Capability("/repo/two")
	expect.Equal(t, r.Exec.Count(double.RemoteCall), 2)
	expect.Equal(t, r.Exec.Count(double.GhAuthCall), 1)
}

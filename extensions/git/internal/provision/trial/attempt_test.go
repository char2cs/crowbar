package trial_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/trial"
)

func TestAttemptPath(t *testing.T) {
	path := "/wt/feat-x"
	attempt := trial.Attempt{Spec: spec.Spec{Path: &path}}
	if got := attempt.Path(); got != path {
		t.Fatalf("path = %q, want %q", got, path)
	}
}

type attemptWithStateCase struct {
	name   string
	phase  spec.Phase
	detail string
}

func TestAttemptWithState(t *testing.T) {
	path := "/wt/feat-x"
	cases := []attemptWithStateCase{
		{name: "busy", phase: spec.PhaseBusy, detail: "Creating worktree"},
		{name: "ready", phase: spec.PhaseReady, detail: ""},
		{name: "failed", phase: spec.PhaseFailed, detail: "boom"},
	}
	verify := func(
		t *testing.T,
		tc attemptWithStateCase,
	) {
		t.Helper()
		attempt := trial.Attempt{Spec: spec.Spec{Key: "k", Path: &path}}
		next := attempt.WithState(tc.phase, tc.detail)
		if next.State != (spec.State{Phase: tc.phase, Detail: tc.detail}) {
			t.Fatalf("state = %+v", next.State)
		}
		if next.Key != "k" || attempt.Spec.State != (spec.State{}) {
			t.Fatalf("attempt spec changed: next=%+v original=%+v", next, attempt.Spec)
		}
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			verify(t, tc)
		})
	}
}

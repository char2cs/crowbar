package integrate_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
)

type withinCase struct {
	name   string
	fault  string
	states []string
	failed bool
	warned bool
	op     bool
}

func (tc withinCase) run(t *testing.T) {
	w := newWorld()
	w.faults[tc.fault] = errBoom
	_, err := w.service().Merge(integrate.MergeRequest{Space: space, Key: aKey})
	if errors.Is(err, errBoom) != tc.failed {
		t.Fatalf("err = %v, want failure %v", err, tc.failed)
	}
	if !slices.Equal(w.states, tc.states) {
		t.Fatalf("states = %v, want %v", w.states, tc.states)
	}
	if (len(w.warns) > 0) != tc.warned {
		t.Fatalf("warns = %v, want warned %v", w.warns, tc.warned)
	}
	if (w.started > 0) != tc.op {
		t.Fatalf("operations started = %d, want started %v", w.started, tc.op)
	}
}

func TestOperationLifecycle(t *testing.T) {
	cases := []withinCase{
		{name: "an operation that cannot start touches nothing", fault: "start", failed: true},
		{
			name:   "folders that cannot be held are released and the operation fails",
			fault:  "state:busy",
			failed: true,
			op:     true,
			states: []string{"wt:a=ready:", "repo:/r=ready:"},
		},
		{
			name:   "a release failure is logged and the merge still succeeds",
			fault:  "state:ready",
			warned: true,
			op:     true,
			states: []string{"wt:a=busy:Merging", "repo:/r=busy:Merging"},
		},
		{
			name:   "a finish failure is logged and the merge still succeeds",
			fault:  "succeed",
			warned: true,
			op:     true,
			states: []string{"wt:a=busy:Merging", "repo:/r=busy:Merging", "wt:a=ready:", "repo:/r=ready:"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

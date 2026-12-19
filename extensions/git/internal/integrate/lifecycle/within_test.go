package lifecycle_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fixture/rootfix"
)

type withinCase struct {
	name   string
	fault  string
	States []string
	Failed bool
	warned bool
	op     bool
}

func (tc withinCase) run(t *testing.T) {
	w := rootfix.NewWorld()
	w.Faults[tc.fault] = rootfix.ErrBoom
	_, err := w.Service().Merge(combine.MergeRequest{Space: rootfix.Space, Key: rootfix.AKey})
	if errors.Is(err, rootfix.ErrBoom) != tc.Failed {
		t.Fatalf("err = %v, want failure %v", err, tc.Failed)
	}
	if !slices.Equal(w.States, tc.States) {
		t.Fatalf("states = %v, want %v", w.States, tc.States)
	}
	if (len(w.Warns) > 0) != tc.warned {
		t.Fatalf("warns = %v, want warned %v", w.Warns, tc.warned)
	}
	if (w.Started > 0) != tc.op {
		t.Fatalf("operations started = %d, want started %v", w.Started, tc.op)
	}
}

func TestOperationLifecycle(t *testing.T) {
	cases := []withinCase{
		{name: "an operation that cannot start touches nothing", fault: "start", Failed: true},
		{
			name:   "folders that cannot be held are released and the operation fails",
			fault:  "state:busy",
			Failed: true,
			op:     true,
			States: []string{"wt:a=ready:", "repo:/r=ready:"},
		},
		{
			name:   "a release failure is logged and the merge still succeeds",
			fault:  "state:ready",
			warned: true,
			op:     true,
			States: []string{"wt:a=busy:Merging", "repo:/r=busy:Merging"},
		},
		{
			name:   "a finish failure is logged and the merge still succeeds",
			fault:  "succeed",
			warned: true,
			op:     true,
			States: []string{"wt:a=busy:Merging", "repo:/r=busy:Merging", "wt:a=ready:", "repo:/r=ready:"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

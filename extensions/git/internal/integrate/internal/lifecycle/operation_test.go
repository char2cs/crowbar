package lifecycle_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fake"
)

type operationCase struct {
	name   string
	fault  string
	states []string
	failed bool
	warned bool
	op     bool
}

func (tc operationCase) run(t *testing.T) {
	w := fake.NewWorld()
	w.Fail(tc.fault, fake.ErrBoom)
	_, err := w.Service().Merge(combine.MergeRequest{Space: fake.Space, Key: fake.AKey})
	if errors.Is(err, fake.ErrBoom) != tc.failed {
		t.Fatalf("err = %v, want failure %v", err, tc.failed)
	}
	if !slices.Equal(w.States(), tc.states) {
		t.Fatalf("states = %v, want %v", w.States(), tc.states)
	}
	if (len(w.Warns()) > 0) != tc.warned {
		t.Fatalf("warns = %v, want warned %v", w.Warns(), tc.warned)
	}
	if (w.Started() > 0) != tc.op {
		t.Fatalf("operations started = %d, want started %v", w.Started(), tc.op)
	}
}

func TestOperationLifecycle(t *testing.T) {
	cases := []operationCase{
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

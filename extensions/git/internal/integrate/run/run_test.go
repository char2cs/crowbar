package run_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/refuse"
	"github.com/char2cs/crowbar/extensions/git/tests/integration"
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
	w := integration.NewWorld()
	w.Fail(tc.fault, integration.ErrBoom)
	_, err := w.Service().Merge(combine.MergeRequest{Space: integration.Space, Key: integration.AKey})
	if errors.Is(err, integration.ErrBoom) != tc.failed {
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
			warned: true,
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

type reasonCase struct {
	name  string
	cause error
	want  string
}

func (tc reasonCase) run(t *testing.T) {
	w := integration.NewWorld()
	w.Fail("merge", tc.cause)
	_, err := w.Service().Merge(combine.MergeRequest{Space: integration.Space, Key: integration.AKey})
	if !errors.Is(err, tc.cause) {
		t.Fatalf("err = %v, want %v", err, tc.cause)
	}
	if got := w.Operation().Reason(); got != tc.want {
		t.Fatalf("reason = %q, want %q", got, tc.want)
	}
	if !slices.ContainsFunc(w.Warns(), func(line string) bool { return strings.Contains(line, err.Error()) }) {
		t.Fatalf("warns = %v, want the whole chain %q", w.Warns(), err)
	}
}

func TestAFailedOperationSaysTheSentenceAndLogsTheChain(t *testing.T) {
	cases := []reasonCase{
		{
			name:  "git's own words",
			cause: &cli.GitError{Op: "merge", ExitCode: 1, Message: "hook says no\nhint: try again"},
			want:  "hook says no",
		},
		{name: "a refusal", cause: refuse.LockedError{Reason: "parent is locked"}, want: "parent is locked"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

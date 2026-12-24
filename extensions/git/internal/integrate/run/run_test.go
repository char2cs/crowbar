package run_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"go.bytecodealliance.org/cm"

	witfolders "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/folders"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/port"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/refuse"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/run"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	domainfolder "github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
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
			name:   "a release failure fails the operation",
			fault:  "state:ready",
			failed: true,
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

type revisedFolders struct {
	port.Folders
	reviser folder.Reviser
}

func (f revisedFolders) SetState(
	space string,
	key string,
	state kind.State,
) error {
	return f.reviser.SetState(space, key, spec.State{Phase: spec.Phase(state.Phase), Detail: state.Detail})
}

type rivalHost struct {
	host *fake.Host
	wins int
}

func (r *rivalHost) folders(
	t *testing.T,
	deps lifecycle.Deps,
) port.Folders {
	t.Helper()
	r.host = fake.NewHost(t.TempDir())
	_, err := r.host.Folders.Upsert(domainfolder.Spec{SpaceID: "s1", Key: "wt:a"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	imports := domainfolder.Table(r.host.Folders)
	list := imports.List
	imports.List = func(spaceID string) cm.Result[witfolders.ErrorShape, cm.List[types.Folder], types.Error] {
		listed := list(spaceID)
		r.reorder(t)
		return listed
	}
	_, _, reviser := folder.New(imports, unobserved{})
	return revisedFolders{Folders: deps.Folders, reviser: reviser}
}

func (r *rivalHost) reorder(t *testing.T) {
	t.Helper()
	if r.wins == 0 {
		return
	}
	r.wins--
	held, _ := r.host.Folders.Find("s1", "wt:a")
	placed := held.Spec
	parent := "user:1"
	placed.Parent = &parent
	if _, err := r.host.Folders.Upsert(placed, nil); err != nil {
		t.Fatal(err)
	}
}

type unobserved struct{}

func (unobserved) Written(spec.Folder) {}

type contendedCase struct {
	name      string
	holdWins  int
	readyWins int
}

func (tc contendedCase) run(t *testing.T) {
	deps := integration.NewWorld().Deps()
	rival := &rivalHost{}
	deps.Folders = rival.folders(t, deps)
	session := run.New(deps)
	job := lifecycle.Job{Kind: "git.reparent", Busy: "Moving", Keys: []string{"wt:a"}}

	rival.wins = tc.holdWins
	operation, err := session.Open("s1", job)
	if err != nil {
		t.Fatalf("open = %v", err)
	}
	rival.wins = tc.readyWins
	if err = session.Finish("s1", job, operation, "", nil); err != nil {
		t.Fatalf("finish = %v", err)
	}

	stored, _ := rival.host.Folders.Find("s1", "wt:a")
	placed := stored.Spec.Parent != nil && *stored.Spec.Parent == "user:1"
	if stored.Spec.State.Phase != domainfolder.PhaseReady || !placed {
		t.Fatalf("stored = %+v, want ready in the user's new place", stored.Spec)
	}
}

func TestAWriteBetweenReadAndUpsertNeverLeavesTheRowBusy(t *testing.T) {
	cases := []contendedCase{
		{name: "while holding", holdWins: 1},
		{name: "while releasing", readyWins: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestARowThatStaysContendedFailsTheOperation(t *testing.T) {
	w := integration.NewWorld()
	w.Fail("state:ready", problem.Error{Kind: problem.KindConflict})
	_, err := w.Service().Merge(combine.MergeRequest{Space: integration.Space, Key: integration.AKey})
	want := "The branch was merged, but its row could not be updated"
	if problem.AsError(err).Message != want || w.Operation().Reason() != want {
		t.Fatalf("err = %v, reason = %q, want %q", err, w.Operation().Reason(), want)
	}
}

type keyedFailures struct {
	port.Folders
	ready map[string]error
}

func (f keyedFailures) SetState(
	space string,
	key string,
	state kind.State,
) error {
	if state.Phase == kind.PhaseReady {
		return f.ready[key]
	}
	return f.Folders.SetState(space, key, state)
}

func TestAnyRowLeftBusyFailsTheOperation(t *testing.T) {
	w := integration.NewWorld()
	deps := w.Deps()
	deps.Folders = keyedFailures{Folders: deps.Folders, ready: map[string]error{
		"wt:a": problem.Error{Kind: problem.KindUnavailable, Message: "down"},
		"wt:b": problem.Error{Kind: problem.KindConflict},
	}}
	session := run.New(deps)
	job := lifecycle.Job{Kind: "git.merge", Busy: "Merging", Stranded: "stranded", Keys: []string{"wt:a", "wt:b"}}
	operation, err := session.Open("s1", job)
	if err != nil {
		t.Fatalf("open = %v", err)
	}
	err = session.Finish("s1", job, operation, "", nil)
	if problem.AsError(err).Message != "stranded" || w.Operation().Reason() != "stranded" {
		t.Fatalf("err = %v, reason = %q", err, w.Operation().Reason())
	}
}

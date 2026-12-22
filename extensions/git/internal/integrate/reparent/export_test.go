package reparent_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/port"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/refuse"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	move "github.com/char2cs/crowbar/extensions/git/internal/merge/move"
	plan "github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
	save "github.com/char2cs/crowbar/extensions/git/internal/merge/save"
)

type operationRecord struct {
	kind   string
	label  string
	folder string
	state  string
	note   string
	reason string
	result result
	world  *World
}

func (o *operationRecord) Kind() string {
	return o.kind
}

func (o *operationRecord) Folder() string {
	return o.folder
}

func (o *operationRecord) State() string {
	return o.state
}

func (o *operationRecord) Note() string {
	return o.note
}

func (o *operationRecord) Failed() bool {
	return o.result == failed
}

func (o *operationRecord) Succeeded() bool {
	return o.result == succeeded
}

func (o *operationRecord) SaveState(state string) {
	o.state = state
}

func (o *operationRecord) Succeed(note string) error {
	o.result = succeeded
	o.note = note
	return o.world.faults["succeed"]
}

func (o *operationRecord) Fail(reason string) error {
	o.result = failed
	o.reason = reason
	return nil
}

const saveFormat = `{"kind":"integrate","folders":[%s]}`

type Reporter interface {
	Helper()
	Fatalf(
		format string,
		args ...any,
	)
}

func RequireFinished(
	t Reporter,
	w *World,
	note string,
) {
	operation := w.Operation()
	if operation.Failed() {
		t.Fatalf("operation failed: %+v", operation)
	}
	if !operation.Succeeded() {
		t.Fatalf("operation did not succeed: %+v", operation)
	}
	if operation.Note() != note {
		t.Fatalf("note = %q, want %q", operation.Note(), note)
	}
}

func Saved(keys ...string) string {
	quoted := make([]string, 0, len(keys))
	for _, key := range keys {
		quoted = append(quoted, `"`+key+`"`)
	}
	return fmt.Sprintf(saveFormat, strings.Join(quoted, ","))
}

func RefusedWith(
	err error,
	reason string,
) bool {
	var refused refuse.Error
	if !errors.As(err, &refused) {
		return false
	}
	return refused.Reason == reason
}

func IsBusy(err error) bool {
	var busy refuse.BusyError
	return errors.As(err, &busy)
}

func RequireKind(
	t Reporter,
	err error,
	variety problem.ErrorKind,
) {
	t.Helper()
	if err == nil || problem.AsError(err).Kind != variety {
		t.Fatalf("err = %v, want kind %q", err, variety)
	}
}

type result int

const (
	pending result = iota
	succeeded
	failed
)

func (w *World) Start(
	variety string,
	label string,
	folder string,
) (
	operation port.Operation,
	err error,
) {
	if err = w.faults["start"]; err != nil {
		return nil, err
	}
	w.started++
	w.operation = &operationRecord{kind: variety, label: label, folder: folder, world: w}
	return w.operation, nil
}

func (w *World) Started() int {
	return w.started
}

func (w *World) Operation() *operationRecord {
	return w.operation
}

var ErrBoom = errors.New("boom")

type World struct {
	folders   []kind.Folder
	live      map[string]bool
	scripts   map[string]cli.Result
	faults    map[string]error
	operation *operationRecord
	states    []string
	moves     []string
	merges    []plan.Request
	reparents []move.ReparentRequest
	commits   []save.CommitRequest
	restored  []string
	refreshed []string
	chosen    scope.Strategy
	stored    []string
	warns     []string
	outcome   plan.Outcome
	started   int
}

func NewWorld() *World {
	return &World{
		folders: tree(),
		live:    map[string]bool{},
		scripts: map[string]cli.Result{},
		faults:  map[string]error{},
		chosen:  scope.StrategySquash,
	}
}

func (w *World) Fail(
	name string,
	err error,
) {
	w.faults[name] = err
}

func (w *World) MarkRunning(
	running ...string,
) {
	for _, folder := range running {
		w.live[folder] = true
	}
}

func (w *World) SetOutcome(outcome plan.Outcome) {
	w.outcome = outcome
}

func (w *World) Deps() lifecycle.Deps {
	return lifecycle.Deps{
		Folders:    w,
		Threads:    w,
		Operations: w,
		Merging:    w,
		Restorer:   w,
		Strategies: w,
		Refresher:  w,
		Git:        w,
		Logger:     w,
	}
}

func (w *World) Service() integrate.Integrator {
	return integrate.New(w.Deps())
}

func (w *World) Warn(message string) {
	w.warns = append(w.warns, message)
}

func (w *World) DidWork() bool {
	if w.started != 0 {
		return true
	}
	if len(w.states) != 0 {
		return true
	}
	return len(w.merges)+len(w.reparents)+len(w.moves) != 0
}

func (w *World) Heal(name string) {
	delete(w.faults, name)
}

const (
	Space     = "space-1"
	RepoKey   = "repo:/r"
	AKey      = "wt:a"
	BKey      = "wt:b"
	CKey      = "wt:c"
	LockedKey = "wt:l"
	UnderLock = "wt:ul"
	HolderKey = "ph:p"
	UnderHold = "wt:uh"
	UserKey   = "user:u"
	UnderUser = "wt:uu"
	LostKey   = "wt:lost"
	otherRepo = "repo:/q"
	OtherKey  = "wt:q1"
)

func tree() []kind.Folder {
	return []kind.Folder{
		{Key: RepoKey, Kind: kind.Repo, Root: "/r", Path: "/r", Branch: "main"},
		worktree(AKey, RepoKey, "/w/a", "feat/a"),
		worktree(BKey, AKey, "/w/b", "feat/b"),
		worktree(CKey, RepoKey, "/w/c", "feat/c"),
		{Key: LockedKey, Parent: RepoKey, Kind: kind.Worktree, Root: "/r", Path: "/w/l", Branch: "protected", Locked: true},
		worktree(UnderLock, LockedKey, "/w/ul", "feat/ul"),
		{Key: HolderKey, Parent: RepoKey, Kind: kind.Placeholder, Root: "/r", Branch: "feat/p"},
		worktree(UnderHold, HolderKey, "/w/uh", "feat/uh"),
		{Key: UserKey, Parent: AKey, Kind: kind.User},
		worktree(UnderUser, UserKey, "/w/uu", "feat/uu"),
		{Key: LostKey, Kind: kind.Worktree, Root: "/r", Path: "/w/lost", Branch: "feat/lost"},
		{Key: otherRepo, Kind: kind.Repo, Root: "/q", Path: "/q", Branch: "main"},
		{Key: OtherKey, Parent: otherRepo, Kind: kind.Worktree, Root: "/q", Path: "/w/q1", Branch: "feat/q"},
	}
}

func worktree(
	key string,
	parent string,
	path string,
	branch string,
) kind.Folder {
	return kind.Folder{Key: key, Parent: parent, Kind: kind.Worktree, Root: "/r", Path: path, Branch: branch}
}

func (w *World) Edit(
	key string,
	change func(*kind.Folder),
) {
	index := slices.IndexFunc(w.folders, func(folder kind.Folder) bool {
		return folder.Key == key
	})
	change(&w.folders[index])
}

func (w *World) List(string) (
	folders []kind.Folder,
	err error,
) {
	return slices.Clone(w.folders), w.faults["list"]
}

func (w *World) SetState(
	_ string,
	key string,
	state kind.State,
) error {
	if err := w.faults["state:"+string(state.Phase)]; err != nil {
		return err
	}
	w.states = append(w.states, fmt.Sprintf("%s=%s:%s", key, state.Phase, state.Detail))
	return nil
}

func (w *World) States() []string {
	return w.states
}

func (w *World) Move(
	_ string,
	key string,
	parent string,
) error {
	if err := w.faults["move"]; err != nil {
		return err
	}
	w.moves = append(w.moves, key+">"+parent)
	return nil
}

func (w *World) Moves() []string {
	return w.moves
}

func (w *World) Running(folder string) (
	running bool,
	err error,
) {
	return w.live[folder], w.faults["running"]
}

func (w *World) Script(
	dir string,
	stdout string,
	args ...string,
) {
	w.scripts[dir+" "+strings.Join(args, " ")] = cli.Result{Stdout: stdout}
}

func (w *World) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	if err = w.faults["git"]; err != nil {
		return cli.Result{}, err
	}
	scripted, found := w.scripts[dir+" "+strings.Join(args, " ")]
	if !found {
		return cli.Result{ExitCode: 1, Stderr: "unscripted"}, nil
	}
	return scripted, nil
}

func (w *World) Merge(req plan.Request) (
	outcome plan.Outcome,
	err error,
) {
	w.merges = append(w.merges, req)
	return w.outcome, w.faults["merge"]
}

func (w *World) Reparent(req move.ReparentRequest) (
	outcome plan.Outcome,
	err error,
) {
	w.reparents = append(w.reparents, req)
	return w.outcome, w.faults["reparent"]
}

func (w *World) Reparents() []move.ReparentRequest {
	return w.reparents
}

func (w *World) Commit(req save.CommitRequest) error {
	w.commits = append(w.commits, req)
	return w.faults["commit"]
}

func (w *World) LeaveAsFound(dir string) error {
	w.restored = append(w.restored, dir)
	return w.faults["restore:"+dir]
}

func (w *World) Strategy(string) (
	strategy scope.Strategy,
	err error,
) {
	return w.chosen, w.faults["strategy"]
}

func (w *World) SetStrategy(
	owner string,
	strategy scope.Strategy,
) error {
	w.stored = append(w.stored, owner+"="+string(strategy))
	return w.faults["set-strategy"]
}

func (w *World) Refresh(
	_ string,
	key string,
) error {
	w.refreshed = append(w.refreshed, key)
	return w.faults["refresh"]
}

func (w *World) Unscript(
	dir string,
	args ...string,
) {
	delete(w.scripts, dir+" "+strings.Join(args, " "))
}

func Invoke(
	t Reporter,
	w *World,
	id string,
	call invocation.Call,
	values string,
) (
	result answer.ActionResult,
	err error,
) {
	routes, _ := w.Service().Actions()
	route, found := routes[id]
	if !found {
		t.Fatalf("no route %q", id)
	}
	call.SpaceID = Space
	return route(call, values)
}

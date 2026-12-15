package integrate_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

const (
	space      = "space-1"
	repoKey    = "repo:/r"
	aKey       = "wt:a"
	bKey       = "wt:b"
	cKey       = "wt:c"
	lockedKey  = "wt:l"
	underLock  = "wt:ul"
	holderKey  = "ph:p"
	underHold  = "wt:uh"
	userKey    = "user:u"
	underUser  = "wt:uu"
	lostKey    = "wt:lost"
	otherRepo  = "repo:/q"
	otherKey   = "wt:q1"
	saveFormat = `{"kind":"integrate","folders":[%s]}`
)

type operationRecord struct {
	kind      string
	label     string
	folder    string
	state     string
	note      string
	reason    string
	succeeded bool
	failed    bool
	world     *world
}

func (o *operationRecord) SaveState(state string) {
	o.state = state
}

func (o *operationRecord) Succeed(note string) error {
	o.succeeded = true
	o.note = note
	return o.world.faults["succeed"]
}

func (o *operationRecord) Fail(reason string) error {
	o.failed = true
	o.reason = reason
	return nil
}

type world struct {
	folders   []integrate.Folder
	running   map[string]bool
	scripts   map[string]cli.Result
	faults    map[string]error
	operation *operationRecord
	states    []string
	moves     []string
	merges    []merge.Request
	reparents []merge.ReparentRequest
	commits   []merge.CommitRequest
	restored  []string
	refreshed []string
	strategy  lock.Strategy
	stored    []string
	warns     []string
	outcome   merge.Outcome
	started   int
}

func newWorld() *world {
	return &world{
		folders:  tree(),
		running:  map[string]bool{},
		scripts:  map[string]cli.Result{},
		faults:   map[string]error{},
		strategy: lock.StrategySquash,
	}
}

func tree() []integrate.Folder {
	return []integrate.Folder{
		{Key: repoKey, Kind: integrate.KindRepo, Root: "/r", Path: "/r", Branch: "main"},
		worktree(aKey, repoKey, "/w/a", "feat/a"),
		worktree(bKey, aKey, "/w/b", "feat/b"),
		worktree(cKey, repoKey, "/w/c", "feat/c"),
		{Key: lockedKey, Parent: repoKey, Kind: integrate.KindWorktree, Root: "/r", Path: "/w/l", Branch: "protected", Locked: true},
		worktree(underLock, lockedKey, "/w/ul", "feat/ul"),
		{Key: holderKey, Parent: repoKey, Kind: integrate.KindPlaceholder, Root: "/r", Branch: "feat/p"},
		worktree(underHold, holderKey, "/w/uh", "feat/uh"),
		{Key: userKey, Parent: aKey, Kind: integrate.KindUser},
		worktree(underUser, userKey, "/w/uu", "feat/uu"),
		{Key: lostKey, Kind: integrate.KindWorktree, Root: "/r", Path: "/w/lost", Branch: "feat/lost"},
		{Key: otherRepo, Kind: integrate.KindRepo, Root: "/q", Path: "/q", Branch: "main"},
		{Key: otherKey, Parent: otherRepo, Kind: integrate.KindWorktree, Root: "/q", Path: "/w/q1", Branch: "feat/q"},
	}
}

func worktree(
	key string,
	parent string,
	path string,
	branch string,
) integrate.Folder {
	return integrate.Folder{Key: key, Parent: parent, Kind: integrate.KindWorktree, Root: "/r", Path: path, Branch: branch}
}

func (w *world) service() *integrate.Service {
	return integrate.New(integrate.Deps{
		Folders:    w,
		Threads:    w,
		Operations: w,
		Merging:    w,
		Restorer:   w,
		Strategies: w,
		Refresher:  w,
		Git:        w,
		Logger:     w,
	})
}

func (w *world) edit(
	key string,
	change func(*integrate.Folder),
) {
	index := slices.IndexFunc(w.folders, func(folder integrate.Folder) bool {
		return folder.Key == key
	})
	change(&w.folders[index])
}

func (w *world) script(
	dir string,
	stdout string,
	args ...string,
) {
	w.scripts[dir+" "+strings.Join(args, " ")] = cli.Result{Stdout: stdout}
}

func (w *world) List(string) (
	folders []integrate.Folder,
	err error,
) {
	return slices.Clone(w.folders), w.faults["list"]
}

func (w *world) SetState(
	_ string,
	key string,
	state integrate.State,
) error {
	if err := w.faults["state:"+string(state.Phase)]; err != nil {
		return err
	}
	w.states = append(w.states, fmt.Sprintf("%s=%s:%s", key, state.Phase, state.Detail))
	return nil
}

func (w *world) Move(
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

func (w *world) Running(folder string) (
	running bool,
	err error,
) {
	return w.running[folder], w.faults["running"]
}

func (w *world) Start(
	kind string,
	label string,
	folder string,
) (
	operation integrate.Operation,
	err error,
) {
	if err = w.faults["start"]; err != nil {
		return nil, err
	}
	w.started++
	w.operation = &operationRecord{kind: kind, label: label, folder: folder, world: w}
	return w.operation, nil
}

func (w *world) Merge(req merge.Request) (
	outcome merge.Outcome,
	err error,
) {
	w.merges = append(w.merges, req)
	return w.outcome, w.faults["merge"]
}

func (w *world) Reparent(req merge.ReparentRequest) (
	outcome merge.Outcome,
	err error,
) {
	w.reparents = append(w.reparents, req)
	return w.outcome, w.faults["reparent"]
}

func (w *world) Commit(req merge.CommitRequest) error {
	w.commits = append(w.commits, req)
	return w.faults["commit"]
}

func (w *world) LeaveAsFound(dir string) error {
	w.restored = append(w.restored, dir)
	return w.faults["restore:"+dir]
}

func (w *world) Strategy(string) (
	strategy lock.Strategy,
	err error,
) {
	return w.strategy, w.faults["strategy"]
}

func (w *world) SetStrategy(
	owner string,
	strategy lock.Strategy,
) error {
	w.stored = append(w.stored, owner+"="+string(strategy))
	return w.faults["set-strategy"]
}

func (w *world) Refresh(
	_ string,
	key string,
) error {
	w.refreshed = append(w.refreshed, key)
	return w.faults["refresh"]
}

func (w *world) Run(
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

func (w *world) Warn(message string) {
	w.warns = append(w.warns, message)
}

func saved(keys ...string) string {
	quoted := make([]string, 0, len(keys))
	for _, key := range keys {
		quoted = append(quoted, `"`+key+`"`)
	}
	return fmt.Sprintf(saveFormat, strings.Join(quoted, ","))
}

var errBoom = errors.New("boom")

func refusedWith(
	err error,
	reason string,
) bool {
	var refused integrate.RefusedError
	if !errors.As(err, &refused) {
		return false
	}
	return refused.Reason == reason
}

func fault(name string) func(*world) {
	return func(w *world) {
		w.faults[name] = errBoom
	}
}

func isBusy(err error) bool {
	var busy integrate.BusyError
	return errors.As(err, &busy)
}

func (w *world) didWork() bool {
	if w.started != 0 {
		return true
	}
	if len(w.states) != 0 {
		return true
	}
	return len(w.merges)+len(w.reparents)+len(w.moves) != 0
}

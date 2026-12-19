package fake

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/parent"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/refuse"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/retry"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/strategy"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/port"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/move"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/save"
)

const (
	Space      = "space-1"
	RepoKey    = "repo:/r"
	AKey       = "wt:a"
	BKey       = "wt:b"
	CKey       = "wt:c"
	LockedKey  = "wt:l"
	UnderLock  = "wt:ul"
	HolderKey  = "ph:p"
	UnderHold  = "wt:uh"
	UserKey    = "user:u"
	UnderUser  = "wt:uu"
	LostKey    = "wt:lost"
	otherRepo  = "repo:/q"
	OtherKey   = "wt:q1"
	saveFormat = `{"kind":"integrate","folders":[%s]}`
)

type World struct {
	Folders   []kind.Folder
	Live      map[string]bool
	Scripts   map[string]cli.Result
	Faults    map[string]error
	Operation *operationRecord
	States    []string
	Moves     []string
	Merges    []plan.Request
	Reparents []move.ReparentRequest
	Commits   []save.CommitRequest
	Restored  []string
	Refreshed []string
	Chosen    scope.Strategy
	Stored    []string
	Warns     []string
	Outcome   plan.Outcome
	Started   int
}

func NewWorld() *World {
	return &World{
		Folders: tree(),
		Live:    map[string]bool{},
		Scripts: map[string]cli.Result{},
		Faults:  map[string]error{},
		Chosen:  scope.StrategySquash,
	}
}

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

func (w *World) Service() *integrate.Service {
	return integrate.New(w.Deps())
}

func (w *World) Committer() *commit.Committer {
	return &commit.Committer{Session: lifecycle.NewSession(w.Deps())}
}

func (w *World) Parenter() *parent.Parenter {
	return &parent.Parenter{Session: lifecycle.NewSession(w.Deps())}
}

func (w *World) Retrier() *retry.Retrier {
	return &retry.Retrier{Session: lifecycle.NewSession(w.Deps())}
}

func (w *World) Strategist() *strategy.Strategist {
	return &strategy.Strategist{Session: lifecycle.NewSession(w.Deps())}
}

func (w *World) Edit(
	key string,
	change func(*kind.Folder),
) {
	index := slices.IndexFunc(w.Folders, func(folder kind.Folder) bool {
		return folder.Key == key
	})
	change(&w.Folders[index])
}

func (w *World) Script(
	dir string,
	stdout string,
	args ...string,
) {
	w.Scripts[dir+" "+strings.Join(args, " ")] = cli.Result{Stdout: stdout}
}

func (w *World) List(string) (
	folders []kind.Folder,
	err error,
) {
	return slices.Clone(w.Folders), w.Faults["list"]
}

func (w *World) SetState(
	_ string,
	key string,
	state kind.State,
) error {
	if err := w.Faults["state:"+string(state.Phase)]; err != nil {
		return err
	}
	w.States = append(w.States, fmt.Sprintf("%s=%s:%s", key, state.Phase, state.Detail))
	return nil
}

func (w *World) Move(
	_ string,
	key string,
	parent string,
) error {
	if err := w.Faults["move"]; err != nil {
		return err
	}
	w.Moves = append(w.Moves, key+">"+parent)
	return nil
}

func (w *World) Running(folder string) (
	running bool,
	err error,
) {
	return w.Live[folder], w.Faults["running"]
}

func (w *World) Start(
	kind string,
	label string,
	folder string,
) (
	operation port.Operation,
	err error,
) {
	if err = w.Faults["start"]; err != nil {
		return nil, err
	}
	w.Started++
	w.Operation = &operationRecord{Kind: kind, Label: label, Folder: folder, world: w}
	return w.Operation, nil
}

func (w *World) Merge(req plan.Request) (
	outcome plan.Outcome,
	err error,
) {
	w.Merges = append(w.Merges, req)
	return w.Outcome, w.Faults["merge"]
}

func (w *World) Reparent(req move.ReparentRequest) (
	outcome plan.Outcome,
	err error,
) {
	w.Reparents = append(w.Reparents, req)
	return w.Outcome, w.Faults["reparent"]
}

func (w *World) Commit(req save.CommitRequest) error {
	w.Commits = append(w.Commits, req)
	return w.Faults["commit"]
}

func (w *World) LeaveAsFound(dir string) error {
	w.Restored = append(w.Restored, dir)
	return w.Faults["restore:"+dir]
}

func (w *World) Strategy(string) (
	strategy scope.Strategy,
	err error,
) {
	return w.Chosen, w.Faults["strategy"]
}

func (w *World) SetStrategy(
	owner string,
	strategy scope.Strategy,
) error {
	w.Stored = append(w.Stored, owner+"="+string(strategy))
	return w.Faults["set-strategy"]
}

func (w *World) Refresh(
	_ string,
	key string,
) error {
	w.Refreshed = append(w.Refreshed, key)
	return w.Faults["refresh"]
}

func (w *World) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	if err = w.Faults["git"]; err != nil {
		return cli.Result{}, err
	}
	scripted, found := w.Scripts[dir+" "+strings.Join(args, " ")]
	if !found {
		return cli.Result{ExitCode: 1, Stderr: "unscripted"}, nil
	}
	return scripted, nil
}

func (w *World) Warn(message string) {
	w.Warns = append(w.Warns, message)
}

func Saved(keys ...string) string {
	quoted := make([]string, 0, len(keys))
	for _, key := range keys {
		quoted = append(quoted, `"`+key+`"`)
	}
	return fmt.Sprintf(saveFormat, strings.Join(quoted, ","))
}

var ErrBoom = errors.New("boom")

func RefusedWith(
	err error,
	reason string,
) bool {
	var refused refuse.RefusedError
	if !errors.As(err, &refused) {
		return false
	}
	return refused.Reason == reason
}

func Fault(name string) func(*World) {
	return func(w *World) {
		w.Faults[name] = ErrBoom
	}
}

func IsBusy(err error) bool {
	var busy refuse.BusyError
	return errors.As(err, &busy)
}

func (w *World) DidWork() bool {
	if w.Started != 0 {
		return true
	}
	if len(w.States) != 0 {
		return true
	}
	return len(w.Merges)+len(w.Reparents)+len(w.Moves) != 0
}

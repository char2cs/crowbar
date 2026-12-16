package discard_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

const (
	space       = "space-1"
	repoKey     = "repo:/r"
	otherKey    = "repo:/q"
	aKey        = "wt:a"
	bKey        = "wt:b"
	cKey        = "wt:c"
	lockedKey   = "wt:l"
	holderKey   = "ph:p"
	userKey     = "user:u"
	defaultKey  = "wt:d"
	otherWtKey  = "wt:q1"
	checkedJSON = `{"kind":"discard","checked":true}`
)

type world struct {
	folders  []discard.Folder
	threads  map[string][]discard.Thread
	risks    map[string]discard.Risk
	queries  []discard.RiskQuery
	calls    []string
	warns    []string
	failures map[string]error
	gitExit  int
}

func newWorld() *world {
	return &world{
		threads:  map[string][]discard.Thread{},
		risks:    map[string]discard.Risk{},
		failures: map[string]error{},
		folders:  tree(),
	}
}

func tree() []discard.Folder {
	return []discard.Folder{
		{Key: repoKey, Kind: discard.KindRepo, Root: "/r", Path: "/r", Branch: "main"},
		worktreeFolder(aKey, repoKey, "/crowbar/a", "feat/a"),
		worktreeFolder(bKey, aKey, "/crowbar/b", "feat/b"),
		lockedFolder(lockedKey, aKey, "/crowbar/l", "protected"),
		worktreeFolder(cKey, lockedKey, "/crowbar/c", "feat/c"),
		{Key: holderKey, Parent: aKey, Kind: discard.KindPlaceholder, Root: "/r", Branch: "feat/p"},
		{Key: userKey, Parent: aKey, Kind: discard.KindUser},
		worktreeFolder(defaultKey, repoKey, "/crowbar/d", "main"),
		{Key: otherKey, Kind: discard.KindRepo, Root: "/q", Path: "/q", Branch: "main"},
		{Key: otherWtKey, Parent: otherKey, Kind: discard.KindWorktree, Root: "/q", Path: "/crowbar/q1", Branch: "feat/q"},
	}
}

func worktreeFolder(
	key string,
	parent string,
	path string,
	branch string,
) discard.Folder {
	return discard.Folder{Key: key, Parent: parent, Kind: discard.KindWorktree, Root: "/r", Path: path, Branch: branch}
}

func lockedFolder(
	key string,
	parent string,
	path string,
	branch string,
) discard.Folder {
	folder := worktreeFolder(key, parent, path, branch)
	folder.Locked = true
	return folder
}

func (w *world) service() *discard.Service {
	return discard.New(discard.Deps{
		Folders:    foldersFake{world: w},
		Threads:    threadsFake{world: w},
		Worktrees:  worktreesFake{world: w},
		Ownership:  w,
		Risks:      w,
		Repos:      w,
		Operations: w,
		Git:        w,
		Logger:     w,
	})
}

func (w *world) edit(
	key string,
	change func(*discard.Folder),
) {
	index := slices.IndexFunc(w.folders, func(folder discard.Folder) bool {
		return folder.Key == key
	})
	change(&w.folders[index])
}

func (w *world) record(call string) error {
	w.calls = append(w.calls, call)
	return w.failures[call]
}

type foldersFake struct {
	world *world
}

func (f foldersFake) List(space string) (
	folders []discard.Folder,
	err error,
) {
	return slices.Clone(f.world.folders), f.world.failures["folders.list"]
}

func (f foldersFake) Reparent(
	space string,
	key string,
	parent string,
) error {
	return f.world.record("folder.reparent " + key + " " + parent)
}

func (f foldersFake) Remove(
	space string,
	key string,
) error {
	return f.world.record("folder.remove " + key)
}

type threadsFake struct {
	world *world
}

func (t threadsFake) List(folder string) (
	threads []discard.Thread,
	err error,
) {
	return t.world.threads[folder], t.world.failures["threads.list "+folder]
}

func (t threadsFake) Delete(id string) error {
	return t.world.record("thread.delete " + id)
}

type worktreesFake struct {
	world *world
}

func (t worktreesFake) Remove(
	repo string,
	path string,
) {
	t.world.calls = append(t.world.calls, "worktree.remove "+path)
}

func (t worktreesFake) ForceRemove(
	repo string,
	path string,
) {
	t.world.calls = append(t.world.calls, "worktree.force "+path)
}

func (t worktreesFake) ReattachMain(
	repo string,
	branch string,
) {
	t.world.calls = append(t.world.calls, "reattach "+repo+" "+branch)
}

func (w *world) Owns(path string) bool {
	return strings.HasPrefix(path, "/crowbar/")
}

func (w *world) Assess(query discard.RiskQuery) (
	risk discard.Risk,
	err error,
) {
	w.queries = append(w.queries, query)
	return w.risks[riskKey(query.Worktree, query.DropBranch)], w.failures["risks"]
}

func riskKey(
	worktree string,
	drop string,
) string {
	return worktree + "|" + drop
}

func (w *world) DefaultBranch(root string) (
	branch string,
	err error,
) {
	return "main", w.failures["default-branch"]
}

func (w *world) Start(
	kind string,
	label string,
	folder string,
) (
	operation discard.Operation,
	err error,
) {
	err = w.record("operation.start " + kind + " " + folder)
	return operationFake{world: w}, err
}

func (w *world) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	err = w.record("git " + dir + " " + strings.Join(args, " "))
	return cli.Result{ExitCode: w.gitExit}, err
}

func (w *world) Warn(message string) {
	w.warns = append(w.warns, message)
}

func (w *world) seed(
	folder string,
	threads ...discard.Thread,
) {
	w.threads[folder] = threads
}

type operationFake struct {
	world *world
}

func (o operationFake) SaveState(state string) {
	o.world.calls = append(o.world.calls, "operation.save "+state)
}

func (o operationFake) Finish(failure error) error {
	outcome := "ok"
	if failure != nil {
		outcome = "failed"
	}
	return o.world.record("operation.finish " + outcome)
}

func requireCalls(
	t *testing.T,
	got []string,
	want []string,
) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("calls:\n got  %s\n want %s", fmt.Sprint(got), fmt.Sprint(want))
	}
}

func requireError[E error](
	t *testing.T,
	err error,
) (target E) {
	t.Helper()
	if !errors.As(err, &target) {
		t.Fatalf("error = %v, want %T", err, target)
	}
	return target
}

func requireQueries(
	t *testing.T,
	got []discard.RiskQuery,
	want []discard.RiskQuery,
) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("risk queries:\n got  %+v\n want %+v", got, want)
	}
}

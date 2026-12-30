package discard_test

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/checkout/note"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/port"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/risk"
	discardtree "github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
)

type world struct {
	folders  []discardtree.Folder
	threads  map[string][]discardtree.Thread
	risks    map[string]risk.Risk
	queries  []risk.Query
	calls    []string
	warns    []string
	failures map[string]error
	gitExit  int
	held     []note.Note
}

func newWorld() *world {
	return &world{
		threads:  map[string][]discardtree.Thread{},
		risks:    map[string]risk.Risk{},
		failures: map[string]error{},
		folders:  tree(),
	}
}

func (w *world) service() discard.Service {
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
		Checkouts:  w,
	})
}

func (w *world) edit(
	key string,
	change func(*discardtree.Folder),
) {
	index := slices.IndexFunc(w.folders, func(folder discardtree.Folder) bool {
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
	folders []discardtree.Folder,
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
	threads []discardtree.Thread,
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

func (t worktreesFake) ForceRemove(
	repo string,
	path string,
) error {
	return t.world.record("worktree.force " + path)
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

func (w *world) Assess(query risk.Query) (
	atRisk risk.Risk,
	err error,
) {
	w.queries = append(w.queries, query)
	return w.risks[riskKey(query.Worktree, query.DropBranch)], w.failures["risks"]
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
	operation port.Operation,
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
	threads ...discardtree.Thread,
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

func (w *world) Held(
	space string,
	root string,
) (
	held []note.Note,
	err error,
) {
	for _, kept := range w.held {
		if kept.Root == root && kept.Detached {
			held = append(held, kept)
		}
	}
	return held, w.failures["held"]
}

func (w *world) Drop(
	space string,
	held note.Note,
) error {
	return w.record("checkout.drop " + held.Path)
}

func (w *world) Forget(
	space string,
	path string,
) error {
	if !slices.ContainsFunc(w.held, func(kept note.Note) bool { return kept.Path == path }) {
		return nil
	}
	return w.record("checkout.forget " + path)
}

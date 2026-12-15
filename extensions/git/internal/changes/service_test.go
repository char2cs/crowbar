package change_test

import (
	changes "github.com/char2cs/crowbar/extensions/git/internal/changes"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/forge"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
)

const (
	space      = "space-1"
	repoKey    = "repo:/r"
	childKey   = "wt:child"
	parentKey  = "wt:parent"
	holderKey  = "ph:p"
	childPath  = "/w/child"
	childName  = "feature"
	parentName = "main"
	forkCommit = "abc123"
)

type world struct {
	folders   map[string]changes.Folder
	parents   map[string]changes.Folder
	snap      status.Snapshot
	point     status.ForkPoint
	summaries []diff.Summary
	threads   []review.Thread
	strategy  lock.Strategy
	pull      *forge.PRInfo
	faults    map[string]error
	diffRefs  []string
	bases     []string
	warns     []string
}

func newWorld() *world {
	return &world{
		folders: map[string]changes.Folder{
			repoKey:   {Key: repoKey, Kind: changes.KindRepo, Path: "/r", Branch: parentName},
			childKey:  {Key: childKey, Kind: changes.KindWorktree, Path: childPath, Branch: childName},
			parentKey: {Key: parentKey, Kind: changes.KindWorktree, Path: "/w/parent", Branch: parentName},
			holderKey: {Key: holderKey, Kind: changes.KindPlaceholder, Branch: "later"},
		},
		parents:  map[string]changes.Folder{childKey: {Key: parentKey, Kind: changes.KindWorktree, Path: "/w/parent", Branch: parentName}},
		snap:     status.Snapshot{Branch: childName},
		point:    status.ForkPoint{Commit: forkCommit, HasCommits: true},
		strategy: lock.StrategyMerge,
		faults:   map[string]error{},
	}
}

func (w *world) service() *changes.Service {
	return changes.New(changes.Deps{
		Folders:    w,
		Status:     w,
		Diff:       w,
		Threads:    w,
		Strategies: w,
		Pulls:      w,
		Logger:     w,
	})
}

func (w *world) Find(
	_ string,
	key string,
) (
	folder changes.Folder,
	found bool,
	err error,
) {
	folder, found = w.folders[key]
	return folder, found, w.faults["find"]
}

func (w *world) OwnedParent(
	_ string,
	key string,
) (
	parent changes.Folder,
	found bool,
	err error,
) {
	parent, found = w.parents[key]
	return parent, found, w.faults["parent"]
}

func (w *world) Read(
	_ string,
	base string,
) (
	snap status.Snapshot,
	err error,
) {
	w.bases = append(w.bases, base)
	return w.snap, w.faults["status"]
}

func (w *world) ForkPoint(
	_ string,
	_ string,
) (
	point status.ForkPoint,
	err error,
) {
	return w.point, w.faults["fork"]
}

func (w *world) Files(
	_ string,
	ref string,
) (
	files []diff.Summary,
	err error,
) {
	w.diffRefs = append(w.diffRefs, ref)
	return w.summaries, w.faults["files"]
}

func (w *world) List(_ string) (
	threads []review.Thread,
	err error,
) {
	return w.threads, w.faults["threads"]
}

func (w *world) Strategy(_ string) (
	strategy lock.Strategy,
	err error,
) {
	return w.strategy, w.faults["strategy"]
}

func (w *world) PollOnView(
	_ string,
	_ string,
) (
	state forge.State,
	err error,
) {
	return forge.State{PR: w.pull}, w.faults["pull"]
}

func (w *world) Warn(message string) {
	w.warns = append(w.warns, message)
}

func ptr[T any](value T) *T {
	return &value
}

package integration

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
)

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

func (w *World) Running(folder string) (
	running bool,
	err error,
) {
	return w.live[folder], w.faults["running"]
}

func (w *World) Refresh(
	_ string,
	key string,
) error {
	w.refreshed = append(w.refreshed, key)
	return w.faults["refresh"]
}

func (w *World) MarkRunning(
	running ...string,
) {
	for _, folder := range running {
		w.live[folder] = true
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

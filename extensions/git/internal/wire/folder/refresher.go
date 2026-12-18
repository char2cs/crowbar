package folder

import (
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/mark"
	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
)

type Refresher struct {
	refreshing Refreshing
}

func NewRefresher(refreshing Refreshing) Refresher {
	return Refresher{refreshing: refreshing}
}

func (r Refresher) Refresh(
	space string,
	stored store.Stored,
) error {
	owner, owned := folderowner.ParseKey(stored.Spec.Key)
	placed := stored.Spec.Path != nil && *stored.Spec.Path != ""
	if !owned || !placed {
		return nil
	}
	at := target{space: space, stored: stored, owner: owner, path: *stored.Spec.Path}
	return errors.Join(r.decorate(at), r.sync(at), r.present(at))
}

func (r Refresher) decorate(at target) error {
	listed, err := r.refreshing.Index.List(at.space)
	if err != nil {
		return fmt.Errorf("folder: list %s: %w", at.space, err)
	}
	place := r.placeOf(at, listed)
	snap, err := r.refreshing.Statuses.Read(at.path, place.Parent)
	if err != nil {
		return fmt.Errorf("folder: status %s: %w", at.path, err)
	}
	place.Branch = snap.Branch
	threads, err := r.threadsOf(at, listed)
	if err != nil {
		return err
	}
	checkout := checkout.Checkout{
		Space:   at.space,
		Folder:  at.stored.ID,
		Path:    at.path,
		Place:   place,
		Added:   snap.Added,
		Deleted: snap.Deleted,
		Pull:    r.pullOf(at.path, snap.Branch),
		Entries: entriesOf(snap),
	}
	if err = r.refreshing.Decorations.Refresh(checkout, threads); err != nil {
		return fmt.Errorf("folder: decorate %s: %w", at.stored.Spec.Key, err)
	}
	return nil
}

func (r Refresher) sync(at target) error {
	if at.owner.Kind == folderowner.KindPlaceholder {
		return nil
	}
	checkout := ignore.Checkout{
		Key:      at.stored.Spec.Key,
		Root:     at.path,
		Kind:     ignore.KindWorktree,
		BadgeKey: folderowner.RepoKey(at.owner.Root),
	}
	if at.owner.Kind == folderowner.KindRepo {
		checkout.Kind = ignore.KindRepo
	}
	if err := r.refreshing.Ignores.Sync(at.space, checkout); err != nil {
		return fmt.Errorf("folder: sync ignores %s: %w", at.stored.Spec.Key, err)
	}
	return nil
}

func (r Refresher) present(at target) error {
	presented := lock.Folder{ID: at.stored.ID, Owner: at.stored.Spec.Key, Kind: lock.Kind(at.owner.Kind)}
	if err := r.refreshing.Locks.SyncUnprotected(presented); err != nil {
		return fmt.Errorf("folder: sync lock %s: %w", at.stored.Spec.Key, err)
	}
	return nil
}

func (r Refresher) pullOf(
	path string,
	branch string,
) checkout.Pull {
	if branch == "" {
		return checkout.PullNone
	}
	state, err := r.refreshing.Pulls.PollOnView(path, branch)
	if err != nil || state.PR == nil {
		return checkout.PullNone
	}
	switch pull := checkout.Pull(state.PR.Status); pull {
	case checkout.PullOpen, checkout.PullMerged, checkout.PullClosed:
		return pull
	default:
		return checkout.PullNone
	}
}

func (r Refresher) threadsOf(
	at target,
	listed []hostfolder.Folder,
) (
	ids []string,
	err error,
) {
	for _, key := range userKeysUnder(listed, at.stored.Spec.Key) {
		threads, listErr := r.refreshing.Threads.List(key)
		if listErr != nil {
			return nil, fmt.Errorf("folder: threads %s: %w", key, listErr)
		}
		for _, thread := range threads {
			ids = append(ids, thread.ID)
		}
	}
	return ids, nil
}

func userKeysUnder(
	listed []hostfolder.Folder,
	owned string,
) (keys []string) {
	keys = []string{owned}
	for next := 0; next < len(keys); next++ {
		keys = appendNew(keys, userChildren(listed, keys[next]))
	}
	return keys
}

func appendNew(
	keys []string,
	more []string,
) []string {
	for _, key := range more {
		if !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	return keys
}

func userChildren(
	listed []hostfolder.Folder,
	parent string,
) (keys []string) {
	for _, candidate := range listed {
		_, isOwned := folderowner.ParseKey(candidate.Spec.Key)
		child := candidate.Spec.Parent != nil && *candidate.Spec.Parent == parent
		if child && !isOwned {
			keys = append(keys, candidate.Spec.Key)
		}
	}
	return keys
}

func (r Refresher) placeOf(
	at target,
	listed []hostfolder.Folder,
) (place checkout.Place) {
	if repo, found := find(listed, folderowner.RepoKey(at.owner.Root)); found {
		place.Repo = repo.Spec.Style.Label
		place.RepoIcon = repo.Spec.Style.Icon
	}
	if at.stored.Spec.Parent != nil {
		place.Parent = r.branchOf(listed, *at.stored.Spec.Parent)
	}
	return place
}

func (r Refresher) branchOf(
	listed []hostfolder.Folder,
	key string,
) string {
	parent, found := find(listed, key)
	owner, owned := folderowner.ParseKey(key)
	if !found || !owned {
		return ""
	}
	if owner.Kind == folderowner.KindPlaceholder {
		return owner.Branch
	}
	if parent.Spec.Path == nil {
		return ""
	}
	entries, err := r.refreshing.Lister.List(owner.Root)
	if err != nil {
		return ""
	}
	for _, entry := range entries {
		if entry.Path == *parent.Spec.Path {
			return entry.Branch
		}
	}
	return ""
}

func find(
	listed []hostfolder.Folder,
	key string,
) (
	found hostfolder.Folder,
	ok bool,
) {
	for _, candidate := range listed {
		if candidate.Spec.Key == key {
			return candidate, true
		}
	}
	return hostfolder.Folder{}, false
}

func entriesOf(snap status.Snapshot) (entries []mark.Entry) {
	entries = make([]mark.Entry, 0, len(snap.Entries))
	for _, entry := range snap.Entries {
		entries = append(entries, mark.Entry{
			Path:       entry.Path,
			Kind:       mark.Kind(entry.Kind),
			Conflicted: slices.Contains(snap.Conflicts, entry.Path),
		})
	}
	return entries
}

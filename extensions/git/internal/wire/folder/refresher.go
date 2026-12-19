package folder

import (
	"errors"
	"fmt"
	"slices"

	domaincheckout "github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/mark"
	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/refresh"
)

type Refresher struct {
	refreshing refresh.Refreshing
}

func NewRefresher(refreshing refresh.Refreshing) Refresher {
	return Refresher{refreshing: refreshing}
}

func (r Refresher) Refresh(
	space string,
	stored store.Stored,
) error {
	owner, owned := domainowner.ParseKey(stored.Spec.Key)
	placed := stored.Spec.Path != nil && *stored.Spec.Path != ""
	if !owned || !placed {
		return nil
	}
	at := refresh.Target{Space: space, Stored: stored, Owner: owner, Path: *stored.Spec.Path}
	return errors.Join(r.decorate(at), r.sync(at), r.present(at))
}

func (r Refresher) decorate(at refresh.Target) error {
	listed, err := r.refreshing.Index.List(at.Space)
	if err != nil {
		return fmt.Errorf("folder: list %s: %w", at.Space, err)
	}
	place := r.placeOf(at, listed)
	snap, err := r.refreshing.Statuses.Read(at.Path, place.Parent)
	if err != nil {
		return fmt.Errorf("folder: status %s: %w", at.Path, err)
	}
	place.Branch = snap.Branch
	threads, err := r.threadsOf(at, listed)
	if err != nil {
		return err
	}
	checkout := domaincheckout.Checkout{
		Space:   at.Space,
		Folder:  at.Stored.ID,
		Path:    at.Path,
		Place:   place,
		Added:   snap.Added,
		Deleted: snap.Deleted,
		Pull:    r.pullOf(at.Path, snap.Branch),
		Entries: entriesOf(snap),
	}
	if err = r.refreshing.Decorations.Refresh(checkout, threads); err != nil {
		return fmt.Errorf("folder: decorate %s: %w", at.Stored.Spec.Key, err)
	}
	return nil
}

func (r Refresher) sync(at refresh.Target) error {
	if at.Owner.Kind == domainowner.KindPlaceholder {
		return nil
	}
	checkout := listing.Checkout{
		Key:      at.Stored.Spec.Key,
		Root:     at.Path,
		Kind:     listing.KindWorktree,
		BadgeKey: domainowner.RepoKey(at.Owner.Root),
	}
	if at.Owner.Kind == domainowner.KindRepo {
		checkout.Kind = listing.KindRepo
	}
	if err := r.refreshing.Ignores.Sync(at.Space, checkout); err != nil {
		return fmt.Errorf("folder: sync ignores %s: %w", at.Stored.Spec.Key, err)
	}
	return nil
}

func (r Refresher) present(at refresh.Target) error {
	presented := site.Folder{ID: at.Stored.ID, Owner: at.Stored.Spec.Key, Kind: scope.Kind(at.Owner.Kind)}
	if err := r.refreshing.Locks.SyncUnprotected(presented); err != nil {
		return fmt.Errorf("folder: sync lock %s: %w", at.Stored.Spec.Key, err)
	}
	return nil
}

func (r Refresher) pullOf(
	path string,
	branch string,
) domaincheckout.Pull {
	if branch == "" {
		return domaincheckout.PullNone
	}
	state, err := r.refreshing.Pulls.PollOnView(path, branch)
	if err != nil || state.PR == nil {
		return domaincheckout.PullNone
	}
	switch pull := domaincheckout.Pull(state.PR.Status); pull {
	case domaincheckout.PullOpen, domaincheckout.PullMerged, domaincheckout.PullClosed:
		return pull
	default:
		return domaincheckout.PullNone
	}
}

func (r Refresher) threadsOf(
	at refresh.Target,
	listed []domainfolder.Folder,
) (
	ids []string,
	err error,
) {
	for _, key := range userKeysUnder(listed, at.Stored.Spec.Key) {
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
	listed []domainfolder.Folder,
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
	listed []domainfolder.Folder,
	parent string,
) (keys []string) {
	for _, candidate := range listed {
		_, isOwned := domainowner.ParseKey(candidate.Spec.Key)
		child := candidate.Spec.Parent != nil && *candidate.Spec.Parent == parent
		if child && !isOwned {
			keys = append(keys, candidate.Spec.Key)
		}
	}
	return keys
}

func (r Refresher) placeOf(
	at refresh.Target,
	listed []domainfolder.Folder,
) (place domaincheckout.Place) {
	if repo, found := find(listed, domainowner.RepoKey(at.Owner.Root)); found {
		place.Repo = repo.Spec.Style.Label
		place.RepoIcon = repo.Spec.Style.Icon
	}
	if at.Stored.Spec.Parent != nil {
		place.Parent = r.branchOf(listed, *at.Stored.Spec.Parent)
	}
	return place
}

func (r Refresher) branchOf(
	listed []domainfolder.Folder,
	key string,
) string {
	parent, found := find(listed, key)
	owner, owned := domainowner.ParseKey(key)
	if !found || !owned {
		return ""
	}
	if owner.Kind == domainowner.KindPlaceholder {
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
	listed []domainfolder.Folder,
	key string,
) (
	found domainfolder.Folder,
	ok bool,
) {
	for _, candidate := range listed {
		if candidate.Spec.Key == key {
			return candidate, true
		}
	}
	return domainfolder.Folder{}, false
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

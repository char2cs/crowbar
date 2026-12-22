package folder

import (
	"errors"
	"fmt"
	"slices"

	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	listing "github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	site "github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	porcelain "github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"

	domaincheckout "github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/mark"
	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/refresh"
)

const statusChangedEvent = "git.status-changed"

type Refresher struct {
	refreshing refresh.Refresh
	events     Events
}

func NewRefresher(
	refreshing refresh.Refresh,
	events Events,
) Refresher {
	return Refresher{refreshing: refreshing, events: events}
}

func (r Refresher) Refresh(
	space string,
	stored store.Entry,
) error {
	owner, owned := domainowner.ParseKey(stored.Spec.Key)
	placed := stored.Spec.Path != nil && *stored.Spec.Path != ""
	if !owned || !placed {
		return nil
	}
	at := refresh.Target{Space: space, Stored: stored, Owner: owner, Path: *stored.Spec.Path}
	polled, decorateErr := r.decorate(at)
	return errors.Join(decorateErr, r.sync(at), r.present(at, polled))
}

func (r Refresher) decorate(at refresh.Target) (
	polled pull.State,
	err error,
) {
	listed, err := r.refreshing.Index.List(at.Space)
	if err != nil {
		return polled, fmt.Errorf("folder: list %s: %w", at.Space, err)
	}
	place := r.placeOf(at, listed)
	snap, err := r.refreshing.Statuses.Read(at.Path, place.Parent)
	if err != nil {
		return polled, fmt.Errorf("folder: status %s: %w", at.Path, err)
	}
	place.Branch = snap.Branch
	polled = r.pollOf(at.Path, snap.Branch)
	threads, err := r.threadsOf(at, listed)
	if err != nil {
		return polled, err
	}
	checkout := domaincheckout.Checkout{
		Space:   at.Space,
		Folder:  at.Stored.ID,
		Path:    at.Path,
		Place:   place,
		Added:   snap.Added,
		Deleted: snap.Deleted,
		Pull:    pullOf(polled),
		Entries: entriesOf(snap),
	}
	if err = r.refreshing.Decorations.Refresh(checkout, threads); err != nil {
		return polled, fmt.Errorf("folder: decorate %s: %w", at.Stored.Spec.Key, err)
	}
	return polled, r.announce(at)
}

func (r Refresher) announce(at refresh.Target) error {
	payload, err := codec.EncodeJSON(statusChanged{FolderKey: at.Stored.Spec.Key, FolderID: at.Stored.ID})
	if err != nil {
		return fmt.Errorf("folder: encode %s: %w", statusChangedEvent, err)
	}
	if err = r.events.Emit(statusChangedEvent, string(payload)); err != nil {
		return fmt.Errorf("folder: emit %s: %w", statusChangedEvent, err)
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

func (r Refresher) present(
	at refresh.Target,
	polled pull.State,
) error {
	syncLock := r.refreshing.Locks.SyncUnprotected
	if polled.Protected {
		syncLock = r.refreshing.Locks.SyncProtected
	}
	presented := site.Folder{ID: at.Stored.ID, Owner: at.Stored.Spec.Key, Kind: scope.Kind(at.Owner.Kind)}
	if err := syncLock(presented); err != nil {
		return fmt.Errorf("folder: sync lock %s: %w", at.Stored.Spec.Key, err)
	}
	return nil
}

func (r Refresher) pollOf(
	path string,
	branch string,
) pull.State {
	if branch == "" {
		return pull.State{}
	}
	state, err := r.refreshing.Pulls.PollOnView(path, branch)
	if err != nil {
		return pull.State{}
	}
	return state
}

func pullOf(state pull.State) domaincheckout.Pull {
	if state.PR == nil {
		return domaincheckout.PullNone
	}
	switch status := domaincheckout.Pull(state.PR.Status); status {
	case domaincheckout.PullNone, domaincheckout.PullOpen, domaincheckout.PullMerged, domaincheckout.PullClosed:
		return status
	default:
		return domaincheckout.PullNone
	}
}

func (r Refresher) threadsOf(
	at refresh.Target,
	listed []spec.Folder,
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
	listed []spec.Folder,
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
	listed []spec.Folder,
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
	listed []spec.Folder,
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
	listed []spec.Folder,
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
	listed []spec.Folder,
	key string,
) (
	found spec.Folder,
	ok bool,
) {
	for _, candidate := range listed {
		if candidate.Spec.Key == key {
			return candidate, true
		}
	}
	return spec.Folder{}, false
}

func entriesOf(snap porcelain.Snapshot) (entries []mark.Entry) {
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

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
	worktreecheckout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	domaincheckout "github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/mark"
	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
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
	at, placed := placedTarget(space, stored)
	if !placed {
		return r.protectUnplaced(space, stored)
	}
	listed, err := r.refreshing.Index.List(space)
	if err != nil {
		err = fmt.Errorf("folder: list %s: %w", space, err)
	}
	worktrees := r.worktreesOnce()
	if vacant(at, worktrees) {
		return errors.Join(r.release(at, listed), r.present(at))
	}
	snap := porcelain.Snapshot{}
	if err == nil {
		snap, err = r.decorate(at, listed, worktrees)
	}
	return errors.Join(err, r.sync(at, snap), r.present(at))
}

func (r Refresher) release(
	at refresh.Target,
	listed []spec.Folder,
) error {
	threads, err := r.threadsOf(at, listed)
	if err != nil {
		return err
	}
	var failures []error
	for _, thread := range threads {
		failures = append(failures, r.refreshing.Decorations.Release(thread))
	}
	return errors.Join(failures...)
}

func (r Refresher) protectUnplaced(
	space string,
	stored store.Entry,
) error {
	owner, owned := domainowner.ParseKey(stored.Spec.Key)
	if !owned || owner.Kind != domainowner.KindPlaceholder {
		return nil
	}
	return presented(refresh.Target{Space: space, Stored: stored, Owner: owner}, r.refreshing.Locks.SyncProtected)
}

func placedTarget(
	space string,
	stored store.Entry,
) (
	target refresh.Target,
	placed bool,
) {
	path := record.PathText(stored.Spec.Path)
	owner, owned := domainowner.ParsePlaced(stored.Spec.Key, path)
	if !owned || path == "" {
		return refresh.Target{}, false
	}
	return refresh.Target{Space: space, Stored: stored, Owner: owner, Path: path}, true
}

func vacant(
	at refresh.Target,
	worktrees func(root string) []worktreecheckout.Entry,
) bool {
	listed := worktrees(at.Owner.Root)
	live := slices.IndexFunc(listed, func(entry worktreecheckout.Entry) bool {
		return entry.At(at.Path) && !entry.Prunable
	})
	if live >= 0 {
		return listed[live].Bare
	}
	phase := at.Stored.Spec.State.Phase
	if phase == record.PhaseFailed || phase == record.PhaseBusy {
		return true
	}
	return at.Path != at.Owner.Root && len(listed) > 0
}

func (r Refresher) worktreesOnce() func(root string) []worktreecheckout.Entry {
	asked := map[string][]worktreecheckout.Entry{}
	return func(root string) []worktreecheckout.Entry {
		if entries, found := asked[root]; found {
			return entries
		}
		entries, err := r.refreshing.Lister.List(root)
		if err != nil {
			entries = nil
		}
		asked[root] = entries
		return entries
	}
}

func (r Refresher) decorate(
	at refresh.Target,
	listed []spec.Folder,
	worktrees func(root string) []worktreecheckout.Entry,
) (
	snap porcelain.Snapshot,
	err error,
) {
	place := placeOf(at, listed, worktrees)
	flag, err := r.refreshing.Statuses.IgnoredFlag(at.Owner.Root)
	if err != nil {
		return snap, fmt.Errorf("folder: status setting %s: %w", at.Owner.Root, err)
	}
	snap, err = r.refreshing.Statuses.ReadWith(at.Path, place.Base, flag)
	if err != nil {
		return snap, fmt.Errorf("folder: status %s: %w", at.Path, err)
	}
	place.Branch = snap.Branch
	threads, err := r.threadsOf(at, listed)
	if err != nil {
		return snap, err
	}
	known, _, err := r.refreshing.Pulls.Load(at.Stored.Spec.Key)
	if err != nil {
		return snap, fmt.Errorf("folder: pull request of %s: %w", at.Stored.Spec.Key, err)
	}
	locked, err := r.refreshing.Guard.Locked(at.Stored.Spec.Key)
	if err != nil {
		return snap, fmt.Errorf("folder: lock of %s: %w", at.Stored.Spec.Key, err)
	}
	checkout := domaincheckout.Checkout{
		Space:   at.Space,
		Folder:  at.Stored.ID,
		Path:    at.Path,
		Title:   titleOf(at.Stored.Spec.Style),
		Place:   place,
		Added:   snap.Added,
		Deleted: snap.Deleted,
		Locked:  locked,
		Pull:    domaincheckout.Pull(known.Of(snap.Branch)),
		Entries: entriesOf(snap),
	}
	if err = r.refreshing.Decorations.Refresh(checkout, threads); err != nil {
		return snap, fmt.Errorf("folder: decorate %s: %w", at.Stored.Spec.Key, err)
	}
	return snap, r.announce(at, threads)
}

func (r Refresher) announce(
	at refresh.Target,
	threads []string,
) error {
	payload, err := codec.EncodeJSON(statusChanged{FolderKey: at.Stored.Spec.Key, FolderID: at.Stored.ID, ThreadIDs: threads})
	if err != nil {
		return fmt.Errorf("folder: encode %s: %w", statusChangedEvent, err)
	}
	if err = r.events.Emit(statusChangedEvent, string(payload)); err != nil {
		return fmt.Errorf("folder: emit %s: %w", statusChangedEvent, err)
	}
	return nil
}

func (r Refresher) sync(
	at refresh.Target,
	snap porcelain.Snapshot,
) error {
	if at.Owner.Kind == domainowner.KindPlaceholder {
		return nil
	}
	checkout := listing.Checkout{
		Key:      at.Stored.Spec.Key,
		Root:     at.Path,
		Kind:     listing.KindWorktree,
		BadgeKey: domainowner.RepoKey(at.Owner.Root),
	}
	for _, entry := range snap.Entries {
		switch entry.Kind {
		case porcelain.KindIgnored:
			checkout.IgnoredEntries = append(checkout.IgnoredEntries, entry.Path)
		case porcelain.KindUntracked:
			checkout.UntrackedEntries = append(checkout.UntrackedEntries, entry.Path)
		case porcelain.KindModified, porcelain.KindAdded, porcelain.KindDeleted, porcelain.KindRenamed:
		}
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
	return presented(at, r.refreshing.Locks.SyncUnprotected)
}

func presented(
	at refresh.Target,
	sync func(site.Folder) error,
) error {
	folder := site.Folder{ID: at.Stored.ID, Owner: at.Stored.Spec.Key, Kind: scope.Kind(at.Owner.Kind)}
	if err := sync(folder); err != nil {
		return fmt.Errorf("folder: sync lock %s: %w", at.Stored.Spec.Key, err)
	}
	return nil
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

func titleOf(style record.Style) string {
	if style.TitleFrom != record.TitleFromLabel {
		return ""
	}
	return style.Label
}

func placeOf(
	at refresh.Target,
	listed []spec.Folder,
	worktrees func(root string) []worktreecheckout.Entry,
) (place domaincheckout.Place) {
	if repo, found := find(listed, domainowner.RepoKey(at.Owner.Root)); found {
		place.Repo = repo.Spec.Style.Label
		place.RepoIcon = repo.Spec.Style.Icon
	}
	if at.Stored.Spec.Parent != nil {
		parent := checkoutOf(listed, *at.Stored.Spec.Parent, worktrees)
		place.Parent, place.Base = parent.Branch, parent.Ref()
	}
	return place
}

func checkoutOf(
	listed []spec.Folder,
	key string,
	worktrees func(root string) []worktreecheckout.Entry,
) worktreecheckout.Entry {
	parent, found := find(listed, key)
	path := ""
	if found && parent.Spec.Path != nil {
		path = *parent.Spec.Path
	}
	owner, owned := domainowner.ParsePlaced(key, path)
	if !found || !owned {
		return worktreecheckout.Entry{}
	}
	if owner.Kind == domainowner.KindPlaceholder {
		return worktreecheckout.Entry{Branch: owner.Branch}
	}
	for _, entry := range worktrees(owner.Root) {
		if entry.Path == path {
			return entry
		}
	}
	return worktreecheckout.Entry{}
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
	conflicted := make(map[string]bool, len(snap.Conflicts))
	for _, path := range snap.Conflicts {
		conflicted[path] = true
	}
	for _, entry := range snap.Entries {
		entries = append(entries, mark.Entry{
			Path:       entry.Path,
			Kind:       mark.Kind(entry.Kind),
			Conflicted: conflicted[entry.Path],
		})
	}
	return entries
}

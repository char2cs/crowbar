package decoration

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persistport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
)

type itemStore struct {
	atomic  persistport.Atomic
	signals signal.Sender
}

func newItemStore(
	atomic persistport.Atomic,
	signals signal.Sender,
) *itemStore {
	return &itemStore{atomic: atomic, signals: signals}
}

func advanceRevision(
	ctx context.Context,
	session persistport.Session,
	space string,
) (
	uint64,
	error,
) {
	if err := session.Revisions.Bump(ctx, space); err != nil {
		return 0, fmt.Errorf("decoration: bump revision %s: %w", space, err)
	}
	revision, err := session.Revisions.Current(ctx, space)
	if err != nil {
		return 0, fmt.Errorf("decoration: read revision %s: %w", space, err)
	}
	return revision, nil
}

func (s *itemStore) Advance(
	ctx context.Context,
	space string,
) (
	revision uint64,
	err error,
) {
	err = s.atomic.Atomically(ctx, func(session persistport.Session) error {
		revision, err = advanceRevision(ctx, session, space)
		return err
	})
	return revision, err
}

func (s *itemStore) Clear(
	ctx context.Context,
	key subject.Key,
) error {
	if err := validateKey(key); err != nil {
		return fmt.Errorf("decoration: clear %s: %w", key, err)
	}
	return s.transact(ctx, func(
		session persistport.Session,
		announced *announcements,
	) error {
		return drop(ctx, session, announced, key)
	})
}

func drop(
	ctx context.Context,
	session persistport.Session,
	announced *announcements,
	key subject.Key,
) error {
	existing, err := session.Entries.Find(ctx, key)
	if err != nil {
		return fmt.Errorf("decoration: find %s: %w", key, err)
	}
	if existing == nil {
		return nil
	}
	return removeEntries(ctx, session, announced, key.Space, []stored.Entry{*existing})
}

func (s *itemStore) DeleteTarget(
	ctx context.Context,
	space string,
	target subject.Target,
) error {
	complete := space != "" && target.ID != "" && target.Kind.Known()
	if !complete {
		return fault.Invalid{Reason: "target is incomplete"}
	}
	return s.removeScope(ctx, subject.Scope{Space: space, Target: target})
}

func (s *itemStore) CloseSpace(
	ctx context.Context,
	space string,
) error {
	if space == "" {
		return fault.Invalid{Reason: "space is empty"}
	}
	return s.removeScope(ctx, subject.Scope{Space: space, Target: subject.Target{Kind: subject.TargetFile}})
}

func (s *itemStore) DeleteExtension(
	ctx context.Context,
	owner extension.ID,
) error {
	if owner == "" {
		return fault.Invalid{Reason: "owner is empty"}
	}
	return s.removeScope(ctx, subject.Scope{Owner: owner})
}

func (s *itemStore) DeleteItems(
	ctx context.Context,
	owner extension.ID,
	drop func(key subject.Key, item stored.Item) bool,
) error {
	if owner == "" {
		return fault.Invalid{Reason: "owner is empty"}
	}
	return s.transact(ctx, func(
		session persistport.Session,
		announced *announcements,
	) error {
		entries, err := session.Scanner.Scan(ctx, subject.Scope{Owner: owner})
		if err != nil {
			return fmt.Errorf("decoration: scan %s: %w", owner, err)
		}
		return pruneBySpace(ctx, session, announced, groupBySpace(entries), drop)
	})
}

func pruneBySpace(
	ctx context.Context,
	session persistport.Session,
	announced *announcements,
	bySpace map[string][]stored.Entry,
	drop func(key subject.Key, item stored.Item) bool,
) error {
	for _, space := range slices.Sorted(maps.Keys(bySpace)) {
		if err := pruneSpace(ctx, session, announced, space, bySpace[space], drop); err != nil {
			return err
		}
	}
	return nil
}

func pruneSpace(
	ctx context.Context,
	session persistport.Session,
	announced *announcements,
	space string,
	entries []stored.Entry,
	drop func(key subject.Key, item stored.Item) bool,
) error {
	remaining := map[subject.Key][]stored.Item{}
	for _, entry := range entries {
		var items []stored.Item
		if err := json.Unmarshal(entry.Items, &items); err != nil {
			return fmt.Errorf("decoration: decode %s: %w", entry.Key, err)
		}
		kept := slices.DeleteFunc(slices.Clone(items), func(
			item stored.Item,
		) bool {
			return drop(entry.Key, item)
		})
		if len(kept) < len(items) {
			remaining[entry.Key] = kept
		}
	}
	if len(remaining) == 0 {
		return nil
	}
	revision, err := advanceRevision(ctx, session, space)
	if err != nil {
		return err
	}
	var change stored.Change
	for _, entry := range slices.SortedFunc(slices.Values(entries), compareEntries) {
		kept, changed := remaining[entry.Key]
		if !changed {
			continue
		}
		if err = replaceItems(ctx, session, &change, entry.Key, kept, revision); err != nil {
			return err
		}
	}
	return announced.add(space, revision, change)
}

func replaceItems(
	ctx context.Context,
	session persistport.Session,
	change *stored.Change,
	key subject.Key,
	items []stored.Item,
	revision uint64,
) error {
	if len(items) == 0 {
		if err := session.Entries.Delete(ctx, key); err != nil {
			return fmt.Errorf("decoration: delete %s: %w", key, err)
		}
		change.Removed = append(change.Removed, key)
		return nil
	}
	payload, err := json.Marshal(items)
	if err != nil {
		return fmt.Errorf("decoration: encode %s: %w", key, err)
	}
	if err = session.Entries.Put(ctx, stored.Entry{Key: key, Items: payload, Revision: revision}); err != nil {
		return fmt.Errorf("decoration: put %s: %w", key, err)
	}
	change.Changed = append(change.Changed, stored.ChangedEntry{Key: key, Items: payload})
	return nil
}

func (s *itemStore) Get(
	ctx context.Context,
	key subject.Key,
) (
	items []stored.Item,
	err error,
) {
	err = s.atomic.Atomically(ctx, func(session persistport.Session) error {
		entry, findErr := session.Entries.Find(ctx, key)
		if findErr != nil {
			return fmt.Errorf("decoration: find %s: %w", key, findErr)
		}
		if entry == nil {
			return nil
		}
		if decodeErr := json.Unmarshal(entry.Items, &items); decodeErr != nil {
			return fmt.Errorf("decoration: decode %s: %w", key, decodeErr)
		}
		return nil
	})
	return items, err
}

func (s *itemStore) removeScope(
	ctx context.Context,
	scope subject.Scope,
) error {
	return s.transact(ctx, func(
		session persistport.Session,
		announced *announcements,
	) error {
		entries, err := session.Scanner.Scan(ctx, scope)
		if err != nil {
			return fmt.Errorf("decoration: scan %v: %w", scope, err)
		}
		return removeBySpace(ctx, session, announced, groupBySpace(entries))
	})
}

func removeBySpace(
	ctx context.Context,
	session persistport.Session,
	announced *announcements,
	bySpace map[string][]stored.Entry,
) error {
	for _, space := range slices.Sorted(maps.Keys(bySpace)) {
		if err := removeEntries(ctx, session, announced, space, bySpace[space]); err != nil {
			return err
		}
	}
	return nil
}

func groupBySpace(
	entries []stored.Entry,
) (
	bySpace map[string][]stored.Entry,
) {
	bySpace = map[string][]stored.Entry{}
	for _, entry := range entries {
		bySpace[entry.Key.Space] = append(bySpace[entry.Key.Space], entry)
	}
	return bySpace
}

func removeEntries(
	ctx context.Context,
	session persistport.Session,
	announced *announcements,
	space string,
	entries []stored.Entry,
) error {
	revision, err := advanceRevision(ctx, session, space)
	if err != nil {
		return err
	}
	var change stored.Change
	for _, entry := range slices.SortedFunc(slices.Values(entries), compareEntries) {
		if err = session.Entries.Delete(ctx, entry.Key); err != nil {
			return fmt.Errorf("decoration: delete %s: %w", entry.Key, err)
		}
		change.Removed = append(change.Removed, entry.Key)
	}
	return announced.add(space, revision, change)
}

func (s *itemStore) Set(
	ctx context.Context,
	key subject.Key,
	items []stored.Item,
) error {
	if len(items) == 0 {
		return s.Clear(ctx, key)
	}
	payload, err := validate(key, items)
	if err != nil {
		return fmt.Errorf("decoration: set %s: %w", key, err)
	}
	return s.transact(ctx, func(
		session persistport.Session,
		announced *announcements,
	) error {
		return write(ctx, session, announced, key, payload)
	})
}

func write(
	ctx context.Context,
	session persistport.Session,
	announced *announcements,
	key subject.Key,
	payload json.RawMessage,
) error {
	existing, err := session.Entries.Find(ctx, key)
	if err != nil {
		return fmt.Errorf("decoration: find %s: %w", key, err)
	}
	if existing != nil && bytes.Equal(existing.Items, payload) {
		return nil
	}
	if existing == nil {
		if err = admit(ctx, session, key); err != nil {
			return err
		}
	}
	revision, err := advanceRevision(ctx, session, key.Space)
	if err != nil {
		return err
	}
	entry := stored.Entry{Key: key, Items: payload, Revision: revision}
	if err = session.Entries.Put(ctx, entry); err != nil {
		return fmt.Errorf("decoration: put %s: %w", key, err)
	}
	return announced.add(key.Space, revision, stored.Change{
		Changed: []stored.ChangedEntry{{Key: key, Items: payload}},
	})
}

func admit(
	ctx context.Context,
	session persistport.Session,
	key subject.Key,
) error {
	class := key.Target.Kind.Class()
	count, err := session.Counter.Count(ctx, key.Owner, class)
	if err != nil {
		return fmt.Errorf("decoration: count %s: %w", key.Owner, err)
	}
	if class.Room(count) <= 0 {
		return fmt.Errorf("decoration: set %s: %w", key, ceiling.ErrFull)
	}
	return nil
}

func (s *itemStore) Snapshot(
	ctx context.Context,
	space string,
) (
	snapshot stored.Snapshot,
	err error,
) {
	err = s.atomic.Atomically(ctx, func(session persistport.Session) error {
		entries, scanErr := session.Scanner.Scan(ctx, subject.Scope{Space: space})
		if scanErr != nil {
			return fmt.Errorf("decoration: scan %s: %w", space, scanErr)
		}
		revision, revisionErr := session.Revisions.Current(ctx, space)
		if revisionErr != nil {
			return fmt.Errorf("decoration: read revision %s: %w", space, revisionErr)
		}
		snapshot = stored.Snapshot{Revision: revision, Entries: byKey(entries)}
		return nil
	})
	return snapshot, err
}

func compareEntries(
	left stored.Entry,
	right stored.Entry,
) int {
	return cmp.Compare(left.Key.String(), right.Key.String())
}

func byKey(
	entries []stored.Entry,
) (
	sorted []stored.Entry,
) {
	keys := make([]string, len(entries))
	order := make([]int, len(entries))
	for i, entry := range entries {
		keys[i], order[i] = entry.Key.String(), i
	}
	slices.SortFunc(order, func(
		left int,
		right int,
	) int {
		return cmp.Compare(keys[left], keys[right])
	})
	sorted = make([]stored.Entry, 0, len(entries))
	for _, i := range order {
		sorted = append(sorted, entries[i])
	}
	return sorted
}

func New(
	atomic persistport.Atomic,
	signals signal.Sender,
) Store {
	held := newItemStore(atomic, signals)
	return held
}

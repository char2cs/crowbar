package decoration

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persistport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

type Store interface {
	Advance(
		ctx context.Context,
		space string,
	) (
		revision uint64,
		err error,
	)
	Clear(
		ctx context.Context,
		key subject.Key,
	) error
	DeleteTarget(
		ctx context.Context,
		space string,
		target subject.Target,
	) error
	CloseSpace(
		ctx context.Context,
		space string,
	) error
	DeleteExtension(
		ctx context.Context,
		owner domain.ExtensionID,
	) error
	Get(
		ctx context.Context,
		key subject.Key,
	) (
		items []facet.Item,
		err error,
	)
	Set(
		ctx context.Context,
		key subject.Key,
		items []facet.Item,
	) error
	Snapshot(
		ctx context.Context,
		space string,
	) (
		snapshot stored.Snapshot,
		err error,
	)
}
type store struct {
	atomic  persistport.Atomic
	signals port.Signaler
}

func New(
	atomic persistport.Atomic,
	signals port.Signaler,
) Store {
	return &store{atomic: atomic, signals: signals}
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

func (s *store) Advance(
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

func (s *store) Clear(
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

func (s *store) DeleteTarget(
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

func (s *store) CloseSpace(
	ctx context.Context,
	space string,
) error {
	if space == "" {
		return fault.Invalid{Reason: "space is empty"}
	}
	return s.removeScope(ctx, subject.Scope{Space: space, Target: subject.Target{Kind: subject.TargetFile}})
}

func (s *store) DeleteExtension(
	ctx context.Context,
	owner domain.ExtensionID,
) error {
	if owner == "" {
		return fault.Invalid{Reason: "owner is empty"}
	}
	return s.removeScope(ctx, subject.Scope{Owner: owner})
}

func (s *store) Get(
	ctx context.Context,
	key subject.Key,
) (
	items []facet.Item,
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

func (s *store) removeScope(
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
	for _, entry := range entries {
		if err = session.Entries.Delete(ctx, entry.Key); err != nil {
			return fmt.Errorf("decoration: delete %s: %w", entry.Key, err)
		}
	}
	announced.add(space, revision)
	return nil
}

func (s *store) Set(
	ctx context.Context,
	key subject.Key,
	items []facet.Item,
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
	announced.add(key.Space, revision)
	return nil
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

func (s *store) Snapshot(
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
		slices.SortFunc(entries, compareEntries)
		snapshot = stored.Snapshot{Revision: revision, Entries: entries}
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

package decoration_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persistport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

const (
	spaceOne = "space-1"
	spaceTwo = "space-2"
	gitOwner = extension.ID("git")
	other    = extension.ID("other")
)

var errCommit = errors.New("commit failed")

type memory struct {
	mu        sync.Mutex
	entries   map[subject.Key]stored.Entry
	revisions map[string]uint64
	signals   []event.Signal
	commitErr error
	emitted   int
}

func newMemory() *memory {
	return &memory{
		entries:   map[subject.Key]stored.Entry{},
		revisions: map[string]uint64{},
	}
}

func (m *memory) Atomically(
	_ context.Context,
	fn func(session persistport.Session) error,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	entries := maps.Clone(m.entries)
	revisions := maps.Clone(m.revisions)
	signals := slices.Clone(m.signals)
	err := fn(persistport.Session{
		Entries:   m,
		Counter:   m,
		Scanner:   m,
		Revisions: m,
	})
	if err == nil {
		err = m.commitErr
	}
	if err != nil {
		m.entries, m.revisions, m.signals = entries, revisions, signals
	}
	return err
}

func (m *memory) Find(
	_ context.Context,
	key subject.Key,
) (
	*stored.Entry,
	error,
) {
	entry, ok := m.entries[key]
	if !ok {
		return nil, nil
	}
	return &entry, nil
}

func (m *memory) Put(
	_ context.Context,
	entry stored.Entry,
) error {
	m.entries[entry.Key] = entry
	return nil
}

func (m *memory) Delete(
	_ context.Context,
	key subject.Key,
) error {
	delete(m.entries, key)
	return nil
}

func (m *memory) Count(
	_ context.Context,
	owner extension.ID,
	class subject.Class,
) (
	count int,
	err error,
) {
	for key := range m.entries {
		isFile := key.Target.Kind == subject.TargetFile
		if key.Owner == owner && isFile == (class == subject.ClassFile) {
			count++
		}
	}
	return count, nil
}

func (m *memory) Scan(
	_ context.Context,
	scope subject.Scope,
) (
	found []stored.Entry,
	err error,
) {
	for key, entry := range m.entries {
		if scopeMatches(scope, key) {
			found = append(found, entry)
		}
	}
	return found, nil
}

func (m *memory) Current(
	_ context.Context,
	space string,
) (
	uint64,
	error,
) {
	return m.revisions[space], nil
}

func (m *memory) Bump(
	_ context.Context,
	space string,
) (
	uint64,
	error,
) {
	m.revisions[space]++
	return m.revisions[space], nil
}

func (m *memory) Signal(
	sig event.Signal,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.signals = append(m.signals, sig)
}

func (m *memory) Emit(
	_ context.Context,
	_ any,
	_ event.Fact,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.emitted++
	return nil
}

func newStore() (
	decoration.Store,
	*memory,
) {
	backing := newMemory()
	return decoration.New(backing, backing), backing
}

func keyOf(
	owner extension.ID,
	space string,
	kind subject.TargetKind,
	id string,
	surface string,
) subject.Key {
	return subject.Key{
		Owner:   owner,
		Space:   space,
		Target:  subject.Target{Kind: kind, ID: id},
		Surface: surface,
	}
}

func itemsOf(
	kind subject.Kind,
	data string,
) []stored.Item {
	return []stored.Item{{Kind: kind, Data: json.RawMessage(data)}}
}

func TestStoreAtomicity(t *testing.T) {
	store, backing := newStore()
	backing.commitErr = errCommit

	err := store.Set(
		context.Background(),
		keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.badges"),
		itemsOf(subject.KindBadge, `{"text":"M"}`),
	)

	require.ErrorIs(t, err, errCommit)
	require.Empty(t, backing.entries)
	require.Zero(t, backing.revisions[spaceOne])
	require.Empty(t, backing.signals)
}

func unloaded(
	signals []event.Signal,
) (
	bare []event.Signal,
) {
	for _, sig := range signals {
		sig.Payload = nil
		bare = append(bare, sig)
	}
	return bare
}

func scopeMatches(
	scope subject.Scope,
	key subject.Key,
) bool {
	return (scope.Owner == "" || scope.Owner == key.Owner) &&
		(scope.Space == "" || scope.Space == key.Space) &&
		(scope.Target.Kind == "" || scope.Target.Kind == key.Target.Kind) &&
		(scope.Target.ID == "" || scope.Target.ID == key.Target.ID)
}

func TestRevisionIncrementsOncePerChange(t *testing.T) {
	store, backing := newStore()
	keyA := keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.badges")
	keyB := keyOf(gitOwner, spaceOne, subject.TargetFolder, "f2", "row.badges")

	require.NoError(t, store.Set(context.Background(), keyA, itemsOf(subject.KindBadge, `{}`)))
	require.NoError(t, store.Set(context.Background(), keyB, itemsOf(subject.KindBadge, `{}`)))
	require.NoError(t, store.Clear(context.Background(), keyA))

	require.Equal(t, uint64(3), backing.revisions[spaceOne])
	require.Equal(t, uint64(2), backing.entries[keyB].Revision)
	require.Equal(t, uint64(3), backing.signals[2].Revision)
}

func TestStoreAdvance_SharesTheCounterWithChanges(t *testing.T) {
	store, backing := newStore()
	key := keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.badges")
	require.NoError(t, store.Set(context.Background(), key, itemsOf(subject.KindBadge, `{}`)))

	advanced, err := store.Advance(context.Background(), spaceOne)

	require.NoError(t, err)
	require.Equal(t, uint64(2), advanced)
	require.Equal(t, uint64(2), backing.revisions[spaceOne])
}

func TestClear(t *testing.T) {
	store, backing := newStore()
	key := keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.badges")
	require.NoError(t, store.Set(context.Background(), key, itemsOf(subject.KindBadge, `{}`)))

	require.NoError(t, store.Clear(context.Background(), key))

	require.Empty(t, backing.entries)
	require.Len(t, backing.signals, 2)
	require.Equal(t, event.Signal{Name: event.DecorationsChanged, Target: spaceOne, Revision: 2}, unloaded(backing.signals)[1])
}

func TestClearMissingEntryIsNotAChange(t *testing.T) {
	store, backing := newStore()

	err := store.Clear(context.Background(), keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.badges"))

	require.NoError(t, err)
	require.Empty(t, backing.signals)
	require.Zero(t, backing.revisions[spaceOne])
}

func TestClearRejectsInvalidKey(t *testing.T) {
	store, _ := newStore()

	err := store.Clear(context.Background(), keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.unknown"))

	require.ErrorIs(t, err, fault.ErrInvalid)
}

func seed(
	t *testing.T,
	store decoration.Store,
) {
	t.Helper()
	keys := []subject.Key{
		keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.badges"),
		keyOf(other, spaceOne, subject.TargetFolder, "f1", "row.badges"),
		keyOf(gitOwner, spaceOne, subject.TargetFolder, "f2", "row.badges"),
		keyOf(gitOwner, spaceOne, subject.TargetFile, "/a", "row.badges"),
		keyOf(gitOwner, spaceTwo, subject.TargetFile, "/b", "row.badges"),
		keyOf(gitOwner, spaceTwo, subject.TargetThread, "t1", "row.badges"),
	}
	for _, key := range keys {
		require.NoError(t, store.Set(context.Background(), key, itemsOf(subject.KindBadge, `{}`)))
	}
}

func TestDeleteTarget(t *testing.T) {
	store, backing := newStore()
	seed(t, store)
	before := len(backing.signals)

	require.NoError(t, store.DeleteTarget(context.Background(), spaceOne, subject.Target{Kind: subject.TargetFolder, ID: "f1"}))

	require.Len(t, backing.entries, 4)
	require.Len(t, backing.signals, before+1)
	require.Equal(t, spaceOne, backing.signals[before].Target)
}

func TestDeleteTargetFileGone(t *testing.T) {
	store, backing := newStore()
	seed(t, store)

	require.NoError(t, store.DeleteTarget(context.Background(), spaceOne, subject.Target{Kind: subject.TargetFile, ID: "/a"}))

	require.NotContains(t, backing.entries, keyOf(gitOwner, spaceOne, subject.TargetFile, "/a", "row.badges"))
	require.Len(t, backing.entries, 5)
}

func TestCloseSpaceDeletesOnlyItsFileEntries(t *testing.T) {
	store, backing := newStore()
	seed(t, store)

	require.NoError(t, store.CloseSpace(context.Background(), spaceOne))

	require.Len(t, backing.entries, 5)
	require.Contains(t, backing.entries, keyOf(gitOwner, spaceTwo, subject.TargetFile, "/b", "row.badges"))
	require.NotContains(t, backing.entries, keyOf(gitOwner, spaceOne, subject.TargetFile, "/a", "row.badges"))
}

func TestDeleteExtensionIsOneChangePerSpace(t *testing.T) {
	store, backing := newStore()
	seed(t, store)
	before := len(backing.signals)

	require.NoError(t, store.DeleteExtension(context.Background(), gitOwner))

	require.Len(t, backing.entries, 1)
	require.Contains(t, backing.entries, keyOf(other, spaceOne, subject.TargetFolder, "f1", "row.badges"))
	require.Len(t, backing.signals, before+2)
	require.Equal(t, spaceOne, backing.signals[before].Target)
	require.Equal(t, spaceTwo, backing.signals[before+1].Target)
}

func TestDeleteNothingIsNotAChange(t *testing.T) {
	store, backing := newStore()

	require.NoError(t, store.DeleteExtension(context.Background(), gitOwner))

	require.Empty(t, backing.signals)
}

func TestDeleteRejectsIncompleteInput(t *testing.T) {
	folder := subject.Target{Kind: subject.TargetFolder, ID: "f1"}
	tests := []struct {
		name string
		call func(decoration.Store) error
	}{
		{"target empty space", func(s decoration.Store) error {
			return s.DeleteTarget(context.Background(), "", folder)
		}},
		{"target zero", func(s decoration.Store) error {
			return s.DeleteTarget(context.Background(), spaceOne, subject.Target{})
		}},
		{"target empty kind", func(s decoration.Store) error {
			return s.DeleteTarget(context.Background(), spaceOne, subject.Target{ID: "f1"})
		}},
		{"target empty id", func(s decoration.Store) error {
			return s.DeleteTarget(context.Background(), spaceOne, subject.Target{Kind: subject.TargetFolder})
		}},
		{"close empty space", func(s decoration.Store) error {
			return s.CloseSpace(context.Background(), "")
		}},
		{"extension empty owner", func(s decoration.Store) error {
			return s.DeleteExtension(context.Background(), "")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, backing := newStore()
			seed(t, store)
			before := len(backing.entries)

			var invalid fault.Invalid
			require.ErrorAs(t, tt.call(store), &invalid)
			require.Len(t, backing.entries, before)
		})
	}
}

func TestGet(t *testing.T) {
	store, _ := newStore()
	key := keyOf(gitOwner, spaceOne, subject.TargetThread, "t1", "thread.notices")
	items := itemsOf(subject.KindNotice, `{"text":"x"}`)
	require.NoError(t, store.Set(context.Background(), key, items))

	tests := []struct {
		name string
		key  subject.Key
		want []stored.Item
	}{
		{"what it last pushed", key, items},
		{"nothing pushed", keyOf(gitOwner, spaceOne, subject.TargetThread, "t2", "thread.notices"), nil},
		{"another extension's items are not visible", keyOf(other, spaceOne, subject.TargetThread, "t1", "thread.notices"), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := store.Get(context.Background(), tt.key)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestRemovalIsOneRevisionPerSpace(t *testing.T) {
	store, backing := newStore()
	seed(t, store)
	before := backing.revisions[spaceOne]

	require.NoError(t, store.DeleteExtension(context.Background(), gitOwner))

	require.Equal(t, before+1, backing.revisions[spaceOne])
	require.Equal(t, before+1, backing.signals[len(backing.signals)-2].Revision)
}

func fill(
	backing *memory,
	kind subject.TargetKind,
	surface string,
	count int,
) {
	for i := range count {
		key := keyOf(gitOwner, spaceOne, kind, fmt.Sprintf("t%d", i), surface)
		backing.entries[key] = stored.Entry{Key: key, Items: json.RawMessage("[]")}
	}
}

func TestSetStoresAndStamps(t *testing.T) {
	store, backing := newStore()
	key := keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.subtitle")

	require.NoError(t, store.Set(context.Background(), key, itemsOf(subject.KindSubtitle, `{"priority":0}`)))
	require.NoError(t, store.Set(context.Background(), key, itemsOf(subject.KindSubtitle, `{"priority":1}`)))

	require.Equal(t, uint64(2), backing.entries[key].Revision)
	require.Equal(t, []event.Signal{
		{Name: event.DecorationsChanged, Target: spaceOne, Revision: 1},
		{Name: event.DecorationsChanged, Target: spaceOne, Revision: 2},
	}, unloaded(backing.signals))
}

func TestSetSamePayloadIsNotAChange(t *testing.T) {
	store, backing := newStore()
	key := keyOf(gitOwner, spaceOne, subject.TargetThread, "t1", "thread.notices")
	items := itemsOf(subject.KindNotice, `{"text":"x"}`)

	require.NoError(t, store.Set(context.Background(), key, items))
	require.NoError(t, store.Set(context.Background(), key, items))

	require.Equal(t, uint64(1), backing.revisions[spaceOne])
	require.Len(t, backing.signals, 1)
}

func TestSetRevisionIsPerSpace(t *testing.T) {
	store, backing := newStore()

	require.NoError(t, store.Set(context.Background(), keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.badges"), itemsOf(subject.KindBadge, `{}`)))
	require.NoError(t, store.Set(context.Background(), keyOf(gitOwner, spaceTwo, subject.TargetFolder, "f2", "row.badges"), itemsOf(subject.KindBadge, `{}`)))

	require.Equal(t, uint64(1), backing.revisions[spaceOne])
	require.Equal(t, uint64(1), backing.revisions[spaceTwo])
}

func TestSetEmptyItemsClears(t *testing.T) {
	store, backing := newStore()
	key := keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.badges")
	require.NoError(t, store.Set(context.Background(), key, itemsOf(subject.KindBadge, `{}`)))

	require.NoError(t, store.Set(context.Background(), key, nil))

	require.Empty(t, backing.entries)
	require.Equal(t, uint64(2), backing.revisions[spaceOne])
}

func TestSetCaps(t *testing.T) {
	tests := []struct {
		name    string
		kind    subject.TargetKind
		surface string
		item    subject.Kind
		limit   int
		other   subject.TargetKind
	}{
		{"folder and thread share a cap", subject.TargetFolder, "row.badges", subject.KindBadge, quota.MaxDecorationsPerKind, subject.TargetFile},
		{"file entries have their own cap", subject.TargetFile, "row.badges", subject.KindBadge, quota.MaxDecorationsPerFileKind, subject.TargetThread},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, backing := newStore()
			fill(backing, tt.kind, tt.surface, tt.limit)

			overflow := keyOf(gitOwner, spaceOne, tt.kind, "overflow", tt.surface)
			err := store.Set(context.Background(), overflow, itemsOf(tt.item, `{}`))

			require.ErrorIs(t, err, ceiling.ErrFull)
			require.Len(t, backing.entries, tt.limit)
			require.NotContains(t, backing.entries, overflow)

			sibling := keyOf(gitOwner, spaceOne, tt.other, "sibling", tt.surface)
			require.NoError(t, store.Set(context.Background(), sibling, itemsOf(tt.item, `{}`)))

			existing := keyOf(gitOwner, spaceOne, tt.kind, "t0", tt.surface)
			require.NoError(t, store.Set(context.Background(), existing, itemsOf(tt.item, `{"text":"new"}`)))

			otherOwner := keyOf(other, spaceOne, tt.kind, "t0", tt.surface)
			require.NoError(t, store.Set(context.Background(), otherOwner, itemsOf(tt.item, `{}`)))
		})
	}
}

func TestSnapshotCarriesRevision(t *testing.T) {
	store, _ := newStore()
	seed(t, store)

	snapshot, err := store.Snapshot(context.Background(), spaceOne)

	require.NoError(t, err)
	require.Equal(t, uint64(4), snapshot.Revision)
	require.Len(t, snapshot.Entries, 4)
	for _, entry := range snapshot.Entries {
		require.Equal(t, spaceOne, entry.Key.Space)
	}
	require.IsIncreasing(t, keysOf(snapshot.Entries))
}

func TestSnapshotOfEmptySpace(t *testing.T) {
	store, _ := newStore()

	snapshot, err := store.Snapshot(context.Background(), spaceOne)

	require.NoError(t, err)
	require.Zero(t, snapshot.Revision)
	require.Empty(t, snapshot.Entries)
}

func TestSnapshotRevisionAdvancesOnRemoval(t *testing.T) {
	store, _ := newStore()
	seed(t, store)
	require.NoError(t, store.DeleteExtension(context.Background(), other))

	snapshot, err := store.Snapshot(context.Background(), spaceOne)

	require.NoError(t, err)
	require.Equal(t, uint64(5), snapshot.Revision)
	require.Len(t, snapshot.Entries, 3)
}

func keysOf(
	entries []stored.Entry,
) (
	keys []string,
) {
	keys = make([]string, 0, len(entries))
	for _, entry := range entries {
		keys = append(keys, entry.Key.String())
	}
	return keys
}

func TestFileBadgesNeverPushOutRowItems(t *testing.T) {
	store, backing := newStore()
	fill(backing, subject.TargetFile, "row.badges", quota.MaxDecorationsPerFileKind)
	require.Error(t, store.Set(context.Background(), keyOf(gitOwner, spaceOne, subject.TargetFile, "extra", "row.badges"), itemsOf(subject.KindBadge, `{}`)))

	subtitle := keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.subtitle")
	require.NoError(t, store.Set(context.Background(), subtitle, itemsOf(subject.KindSubtitle, `{}`)))

	require.Contains(t, backing.entries, subtitle)
	require.Len(t, backing.entries, quota.MaxDecorationsPerFileKind+1)
}

func TestKeyString(t *testing.T) {
	key := keyOf(gitOwner, spaceOne, subject.TargetFile, "/a", "row.badges")

	require.Equal(t, "git/space-1/file//a/row.badges", key.String())
}

func TestSpaceAndPanelTargetsCountWithFoldersAndThreads(t *testing.T) {
	tests := []struct {
		name string
		kind subject.TargetKind
		item subject.Kind
	}{
		{"space", subject.TargetSpace, subject.KindActions},
		{"panel", subject.TargetPanel, subject.KindActions},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, backing := newStore()
			fill(backing, subject.TargetFolder, "row.actions", quota.MaxDecorationsPerKind)

			err := store.Set(context.Background(), keyOf(gitOwner, spaceOne, tt.kind, "x", "row.actions"), itemsOf(tt.item, `{}`))

			require.ErrorIs(t, err, ceiling.ErrFull)
		})
	}
}

func TestDeleteItems(t *testing.T) {
	doomed := itemsOf(subject.KindBadge, `{"tone":"muted"}`)[0]
	other := itemsOf(subject.KindBadge, `{"text":"M"}`)[0]
	mixed := keyOf(gitOwner, spaceOne, subject.TargetFile, "/a", "row.badges")
	emptied := keyOf(gitOwner, spaceOne, subject.TargetFile, "/b", "row.badges")
	untouched := keyOf(gitOwner, spaceTwo, subject.TargetFile, "/c", "row.badges")
	store, backing := newStore()
	require.NoError(t, store.Set(context.Background(), mixed, []stored.Item{doomed, other}))
	require.NoError(t, store.Set(context.Background(), emptied, []stored.Item{doomed}))
	require.NoError(t, store.Set(context.Background(), untouched, []stored.Item{other}))
	before := len(backing.signals)

	err := store.DeleteItems(context.Background(), gitOwner, func(
		_ subject.Key,
		item stored.Item,
	) bool {
		return string(item.Data) == string(doomed.Data)
	})

	require.NoError(t, err)
	kept, err := store.Get(context.Background(), mixed)
	require.NoError(t, err)
	require.Equal(t, []stored.Item{other}, kept)
	require.NotContains(t, backing.entries, emptied)
	require.Equal(t, uint64(3), backing.entries[mixed].Revision)
	require.Equal(t, uint64(1), backing.entries[untouched].Revision)
	require.Len(t, backing.signals, before+1)
	require.Equal(t, spaceOne, backing.signals[before].Target)
}

func TestDeleteItemsRefusesAnEmptyOwner(t *testing.T) {
	store, _ := newStore()

	err := store.DeleteItems(context.Background(), "", func(
		subject.Key,
		stored.Item,
	) bool {
		return true
	})

	require.ErrorIs(t, err, fault.ErrInvalid)
}

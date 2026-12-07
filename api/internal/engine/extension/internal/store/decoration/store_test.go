package decoration_test

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
)

const (
	spaceOne = "space-1"
	spaceTwo = "space-2"
	gitOwner = domain.ExtensionID("git")
	other    = domain.ExtensionID("other")
)

var errEmit = errors.New("emit failed")

type memory struct {
	mu        sync.Mutex
	entries   map[decoration.Key]decoration.Entry
	revisions map[string]uint64
	facts     []event.Fact
	emitErr   error
}

func newMemory() *memory {
	return &memory{
		entries:   map[decoration.Key]decoration.Entry{},
		revisions: map[string]uint64{},
	}
}

func (m *memory) Atomically(
	_ context.Context,
	fn func(session decoration.Session) error,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	entries := maps.Clone(m.entries)
	revisions := maps.Clone(m.revisions)
	facts := slices.Clone(m.facts)
	err := fn(decoration.Session{
		Entries:   m,
		Counter:   m,
		Scanner:   m,
		Revisions: m,
		Native:    m,
	})
	if err != nil {
		m.entries, m.revisions, m.facts = entries, revisions, facts
	}
	return err
}

func (m *memory) Find(
	_ context.Context,
	key decoration.Key,
) (
	*decoration.Entry,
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
	entry decoration.Entry,
) error {
	m.entries[entry.Key] = entry
	return nil
}

func (m *memory) Delete(
	_ context.Context,
	key decoration.Key,
) error {
	delete(m.entries, key)
	return nil
}

func (m *memory) Count(
	_ context.Context,
	owner domain.ExtensionID,
	class decoration.Class,
) (
	count int,
	err error,
) {
	for key := range m.entries {
		isFile := key.Target.Kind == decoration.TargetFile
		if key.Owner == owner && isFile == (class == decoration.ClassFile) {
			count++
		}
	}
	return count, nil
}

func (m *memory) Scan(
	_ context.Context,
	scope decoration.Scope,
) (
	found []decoration.Entry,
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
) error {
	m.revisions[space]++
	return nil
}

type recorder struct{}

func (recorder) Emit(
	_ context.Context,
	tx any,
	fact event.Fact,
) error {
	store, _ := tx.(*memory)
	if store.emitErr != nil {
		return store.emitErr
	}
	store.facts = append(store.facts, fact)
	return nil
}

func newStore() (
	*decoration.Store,
	*memory,
) {
	backing := newMemory()
	return decoration.New(backing, recorder{}), backing
}

func keyOf(
	owner domain.ExtensionID,
	space string,
	kind decoration.TargetKind,
	id string,
	surface string,
) decoration.Key {
	return decoration.Key{
		Owner:   owner,
		Space:   space,
		Target:  decoration.Target{Kind: kind, ID: id},
		Surface: surface,
	}
}

func itemsOf(
	kind decoration.Kind,
	data string,
) []decoration.Item {
	return []decoration.Item{{Kind: kind, Data: json.RawMessage(data)}}
}

func changeOf(
	t *testing.T,
	fact event.Fact,
) (
	change decoration.Change,
) {
	t.Helper()
	require.NoError(t, json.Unmarshal(fact.Payload, &change))
	return change
}

func TestStoreAtomicity(t *testing.T) {
	store, backing := newStore()
	backing.emitErr = errEmit

	err := store.Set(
		context.Background(),
		keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f1", "row.badges"),
		itemsOf(decoration.KindBadge, `{"text":"M"}`),
	)

	require.ErrorIs(t, err, errEmit)
	require.Empty(t, backing.entries)
	require.Zero(t, backing.revisions[spaceOne])
	require.Empty(t, backing.facts)
}

func scopeMatches(
	scope decoration.Scope,
	key decoration.Key,
) bool {
	return (scope.Owner == "" || scope.Owner == key.Owner) &&
		(scope.Space == "" || scope.Space == key.Space) &&
		(scope.Target.Kind == "" || scope.Target.Kind == key.Target.Kind) &&
		(scope.Target.ID == "" || scope.Target.ID == key.Target.ID)
}

package decorationtest

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persistport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func Fill(
	backing *Memory,
	kind subject.TargetKind,
	surface string,
	count int,
) {
	for i := range count {
		key := KeyOf(GitOwner, SpaceOne, kind, fmt.Sprintf("t%d", i), surface)
		backing.Entries[key] = stored.Entry{Key: key, Items: json.RawMessage("[]")}
	}
}

const GitOwner = domain.ExtensionID("git")

func ItemsOf(
	kind facet.Kind,
	data string,
) []facet.Item {
	return []facet.Item{{Kind: kind, Data: json.RawMessage(data)}}
}

func KeyOf(
	owner domain.ExtensionID,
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

type Memory struct {
	Mu        sync.Mutex
	Entries   map[subject.Key]stored.Entry
	Revisions map[string]uint64
	Signals   []event.Signal
	CommitErr error
	Emitted   int
}

func (m *Memory) Atomically(
	_ context.Context,
	fn func(session persistport.Session) error,
) error {
	m.Mu.Lock()
	defer m.Mu.Unlock()
	entries := maps.Clone(m.Entries)
	revisions := maps.Clone(m.Revisions)
	signals := slices.Clone(m.Signals)
	err := fn(persistport.Session{
		Entries:   m,
		Counter:   m,
		Scanner:   m,
		Revisions: m,
	})
	if err == nil {
		err = m.CommitErr
	}
	if err != nil {
		m.Entries, m.Revisions, m.Signals = entries, revisions, signals
	}
	return err
}

func (m *Memory) Find(
	_ context.Context,
	key subject.Key,
) (
	*stored.Entry,
	error,
) {
	entry, ok := m.Entries[key]
	if !ok {
		return nil, nil
	}
	return &entry, nil
}

func (m *Memory) Put(
	_ context.Context,
	entry stored.Entry,
) error {
	m.Entries[entry.Key] = entry
	return nil
}

func (m *Memory) Delete(
	_ context.Context,
	key subject.Key,
) error {
	delete(m.Entries, key)
	return nil
}

func (m *Memory) Count(
	_ context.Context,
	owner domain.ExtensionID,
	class subject.Class,
) (
	count int,
	err error,
) {
	for key := range m.Entries {
		isFile := key.Target.Kind == subject.TargetFile
		if key.Owner == owner && isFile == (class == subject.ClassFile) {
			count++
		}
	}
	return count, nil
}

func (m *Memory) Scan(
	_ context.Context,
	scope subject.Scope,
) (
	found []stored.Entry,
	err error,
) {
	for key, entry := range m.Entries {
		if ScopeMatches(scope, key) {
			found = append(found, entry)
		}
	}
	return found, nil
}

func (m *Memory) Current(
	_ context.Context,
	space string,
) (
	uint64,
	error,
) {
	return m.Revisions[space], nil
}

func (m *Memory) Bump(
	_ context.Context,
	space string,
) error {
	m.Revisions[space]++
	return nil
}

func (m *Memory) Signal(
	sig event.Signal,
) {
	m.Mu.Lock()
	defer m.Mu.Unlock()
	m.Signals = append(m.Signals, sig)
}

func (m *Memory) Emit(
	_ context.Context,
	_ any,
	_ event.Fact,
) error {
	m.Mu.Lock()
	defer m.Mu.Unlock()
	m.Emitted++
	return nil
}

func NewMemory() *Memory {
	return &Memory{
		Entries:   map[subject.Key]stored.Entry{},
		Revisions: map[string]uint64{},
	}
}

func NewStore() (
	*decoration.Store,
	*Memory,
) {
	backing := NewMemory()
	return decoration.New(backing, backing), backing
}

const Other = domain.ExtensionID("other")

func ScopeMatches(
	scope subject.Scope,
	key subject.Key,
) bool {
	return (scope.Owner == "" || scope.Owner == key.Owner) &&
		(scope.Space == "" || scope.Space == key.Space) &&
		(scope.Target.Kind == "" || scope.Target.Kind == key.Target.Kind) &&
		(scope.Target.ID == "" || scope.Target.ID == key.Target.ID)
}

const SpaceOne = "space-1"

const SpaceTwo = "space-2"

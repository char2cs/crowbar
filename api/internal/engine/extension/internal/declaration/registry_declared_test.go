package declaration_test

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/declaration"
	portstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const demoID extension.ID = "demo"

type memory[T any, K comparable] struct {
	mu    sync.Mutex
	items map[K]T
	key   func(T) K
}

func newMemory[T any, K comparable](
	key func(T) K,
) *memory[T, K] {
	return &memory[T, K]{items: map[K]T{}, key: key}
}

func (m *memory[T, K]) FindByKey(
	_ context.Context,
	id K,
) (
	*T,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, found := m.items[id]
	if !found {
		return nil, nil
	}
	return &item, nil
}

func (m *memory[T, K]) FindAll(
	_ context.Context,
) (
	[]T,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Collect(maps.Values(m.items)), nil
}

func (m *memory[T, K]) Save(
	_ context.Context,
	item T,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[m.key(item)] = item
	return nil
}

func (m *memory[T, K]) Delete(
	_ context.Context,
	id K,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, id)
	return nil
}

func (m *memory[T, K]) Atomically(
	_ context.Context,
	fn func(tx portstore.Tx[T, K]) error,
) error {
	return fn(memoryTx[T, K]{m})
}

type memoryTx[T any, K comparable] struct {
	*memory[T, K]
}

func (memoryTx[T, K]) Native() any { return nil }

type emitter struct{}

func (emitter) Emit(
	_ context.Context,
	_ any,
	_ event.Fact,
) error {
	return nil
}

func declaredRegistry(
	t *testing.T,
) (
	reg registry.Registry,
) {
	t.Helper()
	reg = registry.New(
		newMemory(func(item registry.Record) extension.ID { return item.ID }),
		newMemory(func(item registry.Book) extension.ID { return item.Extension }),
		emitter{},
	)
	var entry registry.Entry
	require.NoError(t, json.Unmarshal([]byte(`{"Contributions":{"Views":[{"ID":"side","Entry":"ui/index.html","For":"folder"}],"Decorations":["row.badges"],"Constraints":["move"],"Actions":[{"ID":"demo.act","Surface":"row","Placement":"menu","Label":"Act","On":"always"}],"Handlers":["demo.rename"],"Commands":[{"ID":"demo.open","Title":"Open","When":["space"],"Opens":{"Sidebar":"list"}}],"Sidebars":[{"ID":"list","Title":"List","Icon":"list","Entry":"ui/index.html#list"}],"Events":{"Subscribe":["fs.changed","migrate"]},"Schedule":[{"ID":"poll","Every":"1m","While":"space-open"}]}}`), &entry))
	require.NoError(t, reg.Installing.Install(t.Context(), registry.Candidate{ID: demoID, Release: registry.Release{Version: "1.0.0", Digest: "d"}}))
	require.NoError(t, reg.Installing.Declare(t.Context(), registry.Offer{
		ID:    demoID,
		Entry: entry,
		Emits: []registry.Event{{Name: "demo.changed", Schema: []byte(`{"type":"object"}`)}},
	}))
	return reg
}

func TestDeclared(t *testing.T) {
	tests := []struct {
		name       string
		owner      extension.ID
		panel      string
		event      string
		wantPanel  bool
		wantSchema bool
	}{
		{"what the package declares", demoID, "side", "demo.changed", true, true},
		{"a panel and an event nobody declared", demoID, "other", "demo.other", false, false},
		{"an extension that is not installed", "absent", "side", "absent.changed", false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			declared := declaration.New(declaredRegistry(t).Declared)

			schema, hasSchema := declared.Schema(tt.owner, tt.event)

			require.Equal(t, tt.wantPanel, declared.Owns(tt.owner, tt.panel))
			require.Equal(t, tt.wantSchema, hasSchema)
			require.Equal(t, tt.wantSchema, len(schema) > 0)
		})
	}
}

func TestDeclaredContributions(t *testing.T) {
	tests := []struct {
		name      string
		owner     extension.ID
		surface   string
		id        string
		op        string
		draws     bool
		named     bool
		constrain bool
	}{
		{"an action", demoID, "row.badges", "demo.act", "move", true, true, true},
		{"a handler", demoID, "row.subtitle", "demo.rename", "file-write", false, true, false},
		{"a command", demoID, "thread.notices", "demo.open", "", false, true, false},
		{"nothing listed", demoID, "row.chips", "demo.nope", "copy", false, false, false},
		{"an extension that is not installed", "absent", "row.badges", "demo.act", "move", false, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			declared := declaration.New(declaredRegistry(t).Declared)

			require.Equal(t, tt.draws, declared.Draws(tt.owner, tt.surface))
			require.Equal(t, tt.named, declared.Names(tt.owner, tt.id))
			require.Equal(t, tt.constrain, declared.Constrains(tt.owner, tt.op))
		})
	}
}

func TestDeclaredTakesTheEventsItIsSent(t *testing.T) {
	tests := []struct {
		name  string
		owner extension.ID
		event string
		want  bool
	}{
		{"an event it subscribes to", demoID, "fs.changed", true},
		{"a timer of its schedule", demoID, "timer:poll", true},
		{"an event it does not subscribe to", demoID, "thread.opened", false},
		{"a timer it does not declare", demoID, "timer:other", false},
		{"a name that is no event of Crowbar", demoID, "migrate", false},
		{"an extension that is not installed", "absent", "fs.changed", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			declared := declaration.New(declaredRegistry(t).Declared)

			require.Equal(t, tt.want, declared.Takes(tt.owner, tt.event))
		})
	}
}

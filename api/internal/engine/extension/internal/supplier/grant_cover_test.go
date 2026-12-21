package supplier_test

import (
	"context"
	"maps"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/supplier"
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

type spaces struct {
	held []space.Space
	err  error
}

func (s spaces) Get(
	_ context.Context,
	_ string,
) (
	space.Space,
	error,
) {
	return space.Space{}, nil
}

func (s spaces) List(
	_ context.Context,
) (
	[]space.Space,
	error,
) {
	return s.held, s.err
}

func registryAsking(
	t *testing.T,
	capability registry.Capability,
) (
	reg registry.Registry,
) {
	t.Helper()
	reg = registry.New(
		newMemory(func(item registry.Record) extension.ID { return item.ID }),
		newMemory(func(item registry.Book) extension.ID { return item.Extension }),
		emitter{},
	)
	require.NoError(t, reg.Approvals.Grants().Registering.Register(t.Context(), demoID, registry.Ask{Capabilities: []registry.Capability{capability}}))
	return reg
}

func registryApproved(
	t *testing.T,
	capability registry.Capability,
) (
	reg registry.Registry,
) {
	t.Helper()
	reg = registryAsking(t, capability)
	decision := registry.Decision{Client: "settings", At: time.Unix(1700000000, 0)}
	require.NoError(t, reg.Approvals.Grants().Deciding.Approve(t.Context(), string(demoID)+":"+string(capability), decision))
	return reg
}

func TestCover_CoversPath(t *testing.T) {
	held := []space.Space{{ID: "space-1", Root: "/spaces/one"}, {ID: "space-2", Root: "/spaces/two"}}
	tests := []struct {
		name       string
		capability registry.Capability
		build      func(*testing.T, registry.Capability) registry.Registry
		spaces     spaces
		path       string
		want       bool
	}{
		{"read grant inside a space", registry.FSReadCapability, registryApproved, spaces{held: held}, "/spaces/one/repo", true},
		{"read-write grant inside a space", registry.FSReadWriteCapability, registryApproved, spaces{held: held}, "/spaces/two", true},
		{"grant outside every space", registry.FSReadCapability, registryApproved, spaces{held: held}, "/elsewhere/repo", false},
		{"sibling directory sharing a name prefix", registry.FSReadCapability, registryApproved, spaces{held: held}, "/spaces/one-other", false},
		{"a path climbing out of its space", registry.FSReadCapability, registryApproved, spaces{held: held}, "/spaces/one/../elsewhere", false},
		{"grant not approved", registry.FSReadCapability, registryAsking, spaces{held: held}, "/spaces/one/repo", false},
		{"spaces that cannot be listed", registry.FSReadCapability, registryApproved, spaces{err: context.Canceled}, "/spaces/one/repo", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reg := tt.build(t, tt.capability)

			got := supplier.NewCover(reg.Approvals.Grants().Checking, tt.spaces).CoversPath(t.Context(), demoID, tt.path)

			require.Equal(t, tt.want, got)
		})
	}
}

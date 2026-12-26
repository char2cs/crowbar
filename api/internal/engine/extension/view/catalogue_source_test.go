package view_test

import (
	"context"
	"maps"
	"slices"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/catalogue"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	portstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/view"
)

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

type catalogueCase struct {
	name  string
	offer *registry.Offer
	want  []catalogue.InterfaceView
}

func TestCatalogueSourceCatalogue(t *testing.T) {
	provided := registry.Offer{ID: "forge", Provides: []registry.Interface{{
		Ref:       "forge:review@1.0.0",
		Functions: []registry.Function{{Name: "open"}, {Name: "close"}},
		Events:    []registry.Event{{Name: "opened", Schema: []byte(`{"type":"object"}`)}},
	}}}
	tests := []catalogueCase{
		{name: "nothing declared lists no interface", want: []catalogue.InterfaceView{}},
		{
			name:  "a declared provider lists its functions and events",
			offer: &provided,
			want: []catalogue.InterfaceView{{
				Interface: "forge:review",
				Version:   "1.0.0",
				Provider:  "forge",
				Functions: []string{"open", "close"},
				Events:    []catalogue.EventView{{Name: "opened", Schema: []byte(`{"type":"object"}`)}},
			}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c catalogueCase) check(t *testing.T) {
	reg := registry.New(
		newMemory(func(item registry.Record) extension.ID { return item.ID }),
		newMemory(func(item registry.Book) extension.ID { return item.Extension }),
		emitter{},
	)
	if c.offer != nil {
		require.NoError(t, reg.Installing.Install(t.Context(), registry.Candidate{ID: c.offer.ID, Release: registry.Release{Version: "1.0.0", Digest: "d"}}))
		require.NoError(t, reg.Installing.Declare(t.Context(), *c.offer))
	}

	got := view.NewCatalogueSource(reg.Routing).Catalogue()

	assert.Equal(t, c.want, got.Interfaces)
	assert.Equal(t, reg.Routing.Catalogue().Revision, got.Revision)
}

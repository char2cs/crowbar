package migration_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/migration"
	portstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const demoID = extension.ID("demo")

type memory[T any] struct {
	items map[extension.ID]T
	key   func(T) extension.ID
}

func (m memory[T]) FindByKey(
	_ context.Context,
	id extension.ID,
) (
	*T,
	error,
) {
	item, found := m.items[id]
	if !found {
		return nil, nil
	}
	return &item, nil
}

func (m memory[T]) FindAll(
	_ context.Context,
) (
	all []T,
	err error,
) {
	for _, item := range m.items {
		all = append(all, item)
	}
	return all, nil
}

func (m memory[T]) Save(
	_ context.Context,
	item T,
) error {
	m.items[m.key(item)] = item
	return nil
}

func (m memory[T]) Delete(
	_ context.Context,
	id extension.ID,
) error {
	delete(m.items, id)
	return nil
}

func (m memory[T]) Atomically(
	_ context.Context,
	run func(tx portstore.Tx[T, extension.ID]) error,
) error {
	return run(memoryTx[T]{m})
}

type memoryTx[T any] struct {
	memory[T]
}

func (memoryTx[T]) Native() any { return nil }

type silent struct{}

func (silent) Emit(
	context.Context,
	any,
	event.Fact,
) error {
	return nil
}

func installed(
	t *testing.T,
	held ...registry.Record,
) registry.Registry {
	t.Helper()
	records := memory[registry.Record]{items: map[extension.ID]registry.Record{}, key: func(r registry.Record) extension.ID { return r.ID }}
	for _, record := range held {
		records.items[record.ID] = record
	}
	books := memory[registry.Book]{items: map[extension.ID]registry.Book{}, key: func(b registry.Book) extension.ID { return b.Extension }}
	return registry.New(records, books, silent{})
}

type ran struct {
	from int
	to   int
}

type recordedRunner struct {
	runs []ran
	err  error
}

func (r *recordedRunner) Run(
	_ context.Context,
	_ extension.ID,
	from int,
	to int,
) error {
	r.runs = append(r.runs, ran{from: from, to: to})
	return r.err
}

func TestUpgrade_RunsOnlyForALiveExtensionBehindItsStorage(t *testing.T) {
	refused := errors.New("refused")
	cases := []struct {
		name    string
		desired string
		stored  int
		fails   error
		want    []ran
	}{
		{name: "behind", desired: "enabled", stored: 0, want: []ran{{from: 0, to: 2}}},
		{name: "current", desired: "enabled", stored: 2},
		{name: "off", desired: "disabled", stored: 0},
		{name: "failing", desired: "enabled", stored: 1, fails: refused, want: []ran{{from: 1, to: 2}}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			held := registry.Record{ID: demoID, StorageVersion: tt.stored}
			if tt.desired == "enabled" {
				held.Desired, held.State = "enabled", "idle"
			}
			runner := &recordedRunner{err: tt.fails}
			upgrade := migration.NewUpgrade(installed(t, held), func(extension.ID) bool { return true }, runner)

			err := upgrade.Run(t.Context(), registry.Offer{ID: demoID}, 2)

			require.ErrorIs(t, err, tt.fails)
			require.Equal(t, tt.want, runner.runs)
		})
	}
}

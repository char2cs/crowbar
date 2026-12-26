package migration_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrator"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migratorport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"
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
	from uint32
	to   int
}

type recordedMigrator struct {
	runs []ran
	err  error
}

func (m *recordedMigrator) Migrate(
	_ context.Context,
	request migrator.ExportMigrateRequest,
) (
	bool,
	error,
) {
	m.runs = append(m.runs, ran{from: request.From, to: request.To})
	return false, m.err
}

var errNoInstance = errors.New("no instance")

type countingOpener struct {
	refuses bool
	closes  int
}

func (o *countingOpener) Open(
	context.Context,
) (
	instance.Instance,
	error,
) {
	if o.refuses {
		return nil, errNoInstance
	}
	return idleInstance{}, nil
}

func (o *countingOpener) Close(
	context.Context,
) error {
	o.closes++
	return nil
}

type idleInstance struct {
	instance.Instance
}

func (idleInstance) Close(
	context.Context,
) error {
	return nil
}

func upgrading(
	t *testing.T,
	held registry.Record,
	opener *countingOpener,
	migrating *recordedMigrator,
) migration.Upgrade {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, root.Close()) })
	open := func(
		context.Context,
		extension.ID,
	) (
		instance.Opener,
		error,
	) {
		return opener, nil
	}
	build := func(migratorport.ExportMigratePool) migrator.Run { return migrating }
	enabled := func(extension.ID) bool { return true }
	return migration.NewUpgrade(installed(t, held), enabled, open, build, inflight.New(root), nil, nil)
}

type upgradeCase struct {
	name    string
	live    bool
	stored  int
	refuses bool
	fails   error
	want    []ran
	wantErr error
}

func (tt upgradeCase) run(t *testing.T) {
	held := registry.Record{ID: demoID, StorageVersion: tt.stored}
	if tt.live {
		held.Desired, held.State = "enabled", "idle"
	}
	opener := &countingOpener{refuses: tt.refuses}
	migrating := &recordedMigrator{err: tt.fails}

	err := upgrading(t, held, opener, migrating).Run(t.Context(), registry.Offer{ID: demoID}, 2)

	require.ErrorIs(t, err, tt.wantErr)
	require.Equal(t, tt.want, migrating.runs)
	require.Equal(t, len(tt.want) > 0 || tt.refuses, opener.closes == 1)
}

func TestUpgrade_RunsOnlyForALiveExtensionBehindItsStorage(t *testing.T) {
	refused := errors.New("refused")
	cases := []upgradeCase{
		{name: "behind", live: true, want: []ran{{from: 0, to: 2}}},
		{name: "current", live: true, stored: 2},
		{name: "off"},
		{name: "failing", live: true, stored: 1, fails: refused, want: []ran{{from: 1, to: 2}}, wantErr: refused},
		{name: "no instance opens", live: true, refuses: true, wantErr: errNoInstance},
	}
	for _, tt := range cases {
		t.Run(tt.name, tt.run)
	}
}

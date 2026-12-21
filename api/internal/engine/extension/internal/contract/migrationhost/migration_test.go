package migrationhost_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrationhost"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type handoffResult = witabi.Result[[]witabi.Tuple2[string, []uint8], wittypes.Error]

func keptStore(
	t *testing.T,
) (
	store *migrationhost.MigrationStore,
) {
	t.Helper()
	store = migrationhost.NewMigrationStore(newMemoryRecords())
	require.NoError(t, store.Put(context.Background(), owner, "b", []byte("2")))
	require.NoError(t, store.Put(context.Background(), owner, "a", []byte("1")))
	return store
}

type handoffRun func(
	t *testing.T,
	handoff *migrationhost.Migration,
	store *migrationhost.MigrationStore,
) handoffResult

func runOutside(
	_ *testing.T,
	handoff *migrationhost.Migration,
	_ *migrationhost.MigrationStore,
) (
	result handoffResult,
) {
	result, _ = handoff.Handoff(context.Background())
	return result
}

func runInsideOwner(
	t *testing.T,
	handoff *migrationhost.Migration,
	store *migrationhost.MigrationStore,
) handoffResult {
	t.Helper()
	return handoffInside(t, handoff, store, owner)
}

func runInsideOther(
	t *testing.T,
	handoff *migrationhost.Migration,
	store *migrationhost.MigrationStore,
) handoffResult {
	t.Helper()
	return handoffInside(t, handoff, store, "other")
}

func handoffInside(
	t *testing.T,
	handoff *migrationhost.Migration,
	store *migrationhost.MigrationStore,
	extension extension.ID,
) (
	result handoffResult,
) {
	t.Helper()
	err := migrationhost.NewMigrationTransaction(store).Transact(context.Background(), extension, captureHandoff(handoff, &result))
	require.NoError(t, err)
	return result
}

func captureHandoff(
	handoff *migrationhost.Migration,
	into *handoffResult,
) func(ctx context.Context) error {
	return func(ctx context.Context) (err error) {
		*into, err = handoff.Handoff(ctx)
		return err
	}
}

func TestMigrationHandoff(t *testing.T) {
	invalid := wittypes.ErrorInvalid{Value: "handoff is valid only inside migrate"}
	tests := []struct {
		name   string
		run    handoffRun
		failed bool
		want   []witabi.Tuple2[string, []uint8]
		err    wittypes.Error
	}{
		{
			name: "inside migrate it returns the records in key order",
			run:  runInsideOwner,
			want: []witabi.Tuple2[string, []uint8]{{F0: "a", F1: []byte("1")}, {F0: "b", F1: []byte("2")}},
		},
		{name: "outside migrate it is invalid", run: runOutside, failed: true, err: invalid},
		{name: "inside another extension's migrate it is invalid", run: runInsideOther, failed: true, err: invalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := keptStore(t)

			result := tt.run(t, migrationhost.NewMigration(owner, store), store)

			require.Equal(t, tt.failed, result.Failed)
			require.Equal(t, tt.err, result.Err)
			require.Equal(t, tt.want, result.Ok)
		})
	}
}

func TestMigrationHandoffSurfacesStoreFailure(t *testing.T) {
	records := newMemoryRecords()
	records.failure = errors.New("disk")
	failing := migrationhost.NewMigration(owner, migrationhost.NewMigrationStore(records))

	result := handoffInside(t, failing, migrationhost.NewMigrationStore(newMemoryRecords()), owner)

	require.True(t, result.Failed)
	require.IsType(t, wittypes.ErrorFailed{}, result.Err)
}

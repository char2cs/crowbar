package migrationhost_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/migrationhost/migrationtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost/storagetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type handoffResult = runtime.Result[[]runtime.Tuple2[string, []uint8], runtime.Error]

func keptStore(
	t *testing.T,
) (
	store *migrationhost.Store,
) {
	t.Helper()
	store = migrationhost.NewStore(migrationtest.NewMemoryRecords())
	require.NoError(t, store.Put(context.Background(), storagetest.Owner, "b", []byte("2")))
	require.NoError(t, store.Put(context.Background(), storagetest.Owner, "a", []byte("1")))
	return store
}

type handoffRun func(
	t *testing.T,
	handoff *migrationhost.Migration,
	store *migrationhost.Store,
) handoffResult

func runOutside(
	_ *testing.T,
	handoff *migrationhost.Migration,
	_ *migrationhost.Store,
) (
	result handoffResult,
) {
	result, _ = handoff.Handoff(context.Background())
	return result
}

func runInsideOwner(
	t *testing.T,
	handoff *migrationhost.Migration,
	store *migrationhost.Store,
) handoffResult {
	t.Helper()
	return handoffInside(t, handoff, store, storagetest.Owner)
}

func runInsideOther(
	t *testing.T,
	handoff *migrationhost.Migration,
	store *migrationhost.Store,
) handoffResult {
	t.Helper()
	return handoffInside(t, handoff, store, "other")
}

func handoffInside(
	t *testing.T,
	handoff *migrationhost.Migration,
	store *migrationhost.Store,
	extension domain.ExtensionID,
) (
	result handoffResult,
) {
	t.Helper()
	err := migrationhost.NewTransaction(store).Transact(context.Background(), extension, captureHandoff(handoff, &result))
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
	invalid := runtime.ErrorInvalid{Value: "handoff is valid only inside migrate"}
	tests := []struct {
		name   string
		run    handoffRun
		failed bool
		want   []runtime.Tuple2[string, []uint8]
		err    runtime.Error
	}{
		{
			name: "inside migrate it returns the records in key order",
			run:  runInsideOwner,
			want: []runtime.Tuple2[string, []uint8]{{F0: "a", F1: []byte("1")}, {F0: "b", F1: []byte("2")}},
		},
		{name: "outside migrate it is invalid", run: runOutside, failed: true, err: invalid},
		{name: "inside another extension's migrate it is invalid", run: runInsideOther, failed: true, err: invalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := keptStore(t)

			result := tt.run(t, migrationhost.New(storagetest.Owner, store), store)

			require.Equal(t, tt.failed, result.Failed)
			require.Equal(t, tt.err, result.Err)
			require.Equal(t, tt.want, result.Ok)
		})
	}
}

func TestMigrationHandoffSurfacesStoreFailure(t *testing.T) {
	records := migrationtest.NewMemoryRecords()
	records.Failure = errors.New("disk")
	failing := migrationhost.New(storagetest.Owner, migrationhost.NewStore(records))

	result := handoffInside(t, failing, migrationhost.NewStore(migrationtest.NewMemoryRecords()), storagetest.Owner)

	require.True(t, result.Failed)
	require.IsType(t, runtime.ErrorFailed{}, result.Err)
}

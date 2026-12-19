package migrationhost_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/migrationhost"
)

func putAll(
	store migrationhost.Store,
	puts map[string]string,
) error {
	for key, value := range puts {
		if err := store.Put(context.Background(), Owner, key, []byte(value)); err != nil {
			return err
		}
	}
	return nil
}

func TestMigrationStore(t *testing.T) {
	tests := []struct {
		name      string
		puts      map[string]string
		discarded domain.ExtensionID
		want      map[string][]byte
	}{
		{name: "nothing kept reads empty", want: map[string][]byte{}},
		{name: "puts accumulate per key", puts: map[string]string{"a": "1", "b": "2"}, want: map[string][]byte{"a": []byte("1"), "b": []byte("2")}},
		{name: "discard drops every record", puts: map[string]string{"a": "1"}, discarded: Owner, want: map[string][]byte{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := migrationhost.NewStore(NewMemoryRecords())
			require.NoError(t, putAll(store, tt.puts))
			require.NoError(t, store.Discard(context.Background(), tt.discarded))

			got, err := store.Read(context.Background(), Owner)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestMigrationStoreKeepsOwnersApart(t *testing.T) {
	store := migrationhost.NewStore(NewMemoryRecords())
	require.NoError(t, store.Put(context.Background(), Owner, "a", []byte("1")))

	got, err := store.Read(context.Background(), "other")

	require.NoError(t, err)
	require.Empty(t, got)
}

func TestMigrationStoreSurfacesStoreFailures(t *testing.T) {
	boom := errors.New("disk")
	records := NewMemoryRecords()
	records.Failure = boom
	store := migrationhost.NewStore(records)

	require.ErrorIs(t, store.Put(context.Background(), Owner, "a", nil), boom)
	_, readErr := store.Read(context.Background(), Owner)
	require.ErrorIs(t, readErr, boom)
	require.ErrorIs(t, store.Discard(context.Background(), Owner), boom)
}

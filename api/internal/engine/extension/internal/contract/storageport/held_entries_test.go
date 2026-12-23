package storageport_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/storage/held"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storageport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
)

func TestHeldEntriesRevisions(t *testing.T) {
	ctx := context.Background()
	revision := func(value uint64) *uint64 { return &value }
	tests := []struct {
		name string
		key  string
		only *uint64
		want uint64
		fail bool
	}{
		{name: "an overwrite advances", key: "kept", want: 2},
		{name: "a matching revision", key: "kept", only: revision(1), want: 2},
		{name: "a stale revision", key: "kept", only: revision(7), fail: true},
		{name: "a create of a new key", key: "new", only: revision(0), want: 1},
		{name: "a revision of a new key", key: "new", only: revision(3), fail: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ports := storageport.NewHeld(owner, newBase().ports()).Ports()

			got, err := ports.Writes.Set(ctx, owner, tt.key, []byte("v"), tt.only)

			if tt.fail {
				require.ErrorAs(t, err, &storageop.Conflict{})
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestHeldEntriesShowTheirWritesAndKeepTheStoreAsItWas(t *testing.T) {
	ctx := context.Background()
	stored := newBase()
	subject := storageport.NewHeld(owner, stored.ports())
	ports := subject.Ports()

	_, err := ports.Writes.Set(ctx, owner, "fresh", []byte("new"), nil)
	require.NoError(t, err)
	require.NoError(t, ports.Writes.Delete(ctx, owner, "gone", nil))
	require.NoError(t, ports.Writes.Delete(ctx, owner, "never", nil))
	_, found, err := ports.Entries.Get(ctx, owner, "gone")
	require.NoError(t, err)
	keys, err := ports.Entries.List(ctx, owner, "")
	require.NoError(t, err)

	require.False(t, found)
	require.Equal(t, []string{"fresh", "kept"}, keys)
	require.Equal(t, newBase().entries, stored.entries)
	require.Equal(t, []held.Entry{
		{Key: "fresh", Value: []byte("new"), Revision: 1},
		{Key: "gone", Revision: 3, Deleted: true},
	}, subject.Changes().Entries)
}

func TestHeldEntriesBatchIsAllOrNothing(t *testing.T) {
	ctx := context.Background()
	stale := uint64(9)
	subject := storageport.NewHeld(owner, newBase().ports())

	err := subject.Ports().Batches.Batch(ctx, owner, []storageop.StorageOp{
		{Kind: storageop.StorageSet, Key: "fresh", Value: []byte("v")},
		{Kind: storageop.StorageDelete, Key: "kept", IfRevision: &stale},
	})

	require.ErrorAs(t, err, &storageop.Conflict{})
	require.Empty(t, subject.Changes().Entries)
}

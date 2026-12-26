package overlay_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/overlay"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/storage/changeset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
)

type revisionCase struct {
	name string
	key  string
	only *uint64
	want uint64
	fail bool
}

func TestEntriesRevisions(t *testing.T) {
	revision := func(value uint64) *uint64 { return &value }
	tests := []revisionCase{
		{name: "an overwrite advances", key: "kept", want: 2},
		{name: "a matching revision", key: "kept", only: revision(1), want: 2},
		{name: "a stale revision", key: "kept", only: revision(7), fail: true},
		{name: "a create of a new key", key: "new", only: revision(0), want: 1},
		{name: "a revision of a new key", key: "new", only: revision(3), fail: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func (c revisionCase) check(t *testing.T) {
	ports := overlay.New(owner, newBase().ports()).Ports()

	got, err := ports.Writes.Set(context.Background(), owner, c.key, []byte("v"), c.only)

	if c.fail {
		require.ErrorAs(t, err, &storageop.Conflict{})
		return
	}
	require.NoError(t, err)
	require.Equal(t, c.want, got)
}

func TestEntriesShowTheirWritesAndKeepTheStoreAsItWas(t *testing.T) {
	ctx := context.Background()
	stored := newBase()
	subject := overlay.New(owner, stored.ports())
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
	require.Equal(t, []changeset.Entry{
		{Key: "fresh", Value: []byte("new"), Revision: 1},
		{Key: "gone", Revision: 3, Deleted: true},
	}, subject.Changes().Entries)
}

func TestEntriesBatchIsAllOrNothing(t *testing.T) {
	ctx := context.Background()
	stale := uint64(9)
	subject := overlay.New(owner, newBase().ports())

	err := subject.Ports().Batches.Batch(ctx, owner, []storageop.StorageOp{
		{Kind: storageop.StorageSet, Key: "fresh", Value: []byte("v")},
		{Kind: storageop.StorageDelete, Key: "kept", IfRevision: &stale},
	})

	require.ErrorAs(t, err, &storageop.Conflict{})
	require.Empty(t, subject.Changes().Entries)
}

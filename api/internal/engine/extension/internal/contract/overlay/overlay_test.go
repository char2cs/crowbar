package overlay_test

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/overlay"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/storage/changeset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storageport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
)

const owner extension.ID = "demo"

type base struct {
	entries map[string]storageop.Entry
	blobs   map[string][]byte
	refusal error
	failure error
}

func newBase() *base {
	return &base{
		entries: map[string]storageop.Entry{
			"kept": {Value: []byte("original"), Revision: 1},
			"gone": {Value: []byte("bye"), Revision: 2},
		},
		blobs: map[string][]byte{"icon": []byte("old icon"), "old": []byte("legacy")},
	}
}

func (b *base) ports() storageport.StoragePorts {
	return storageport.StoragePorts{Entries: b, Blobs: b, Usage: b, Commits: b}
}

func (b *base) Get(
	_ context.Context,
	_ extension.ID,
	key string,
) (
	storageop.Entry,
	bool,
	error,
) {
	entry, found := b.entries[key]
	return entry, found, b.failure
}

func (b *base) List(
	_ context.Context,
	_ extension.ID,
	prefix string,
) (
	[]string,
	error,
) {
	return prefixed(slices.Collect(maps.Keys(b.entries)), prefix), b.failure
}

func (b *base) GetBlob(
	_ context.Context,
	_ extension.ID,
	key string,
) (
	[]byte,
	bool,
	error,
) {
	data, found := b.blobs[key]
	return data, found, b.failure
}

func (b *base) ListBlobs(
	_ context.Context,
	_ extension.ID,
	prefix string,
) (
	[]string,
	error,
) {
	return prefixed(slices.Collect(maps.Keys(b.blobs)), prefix), b.failure
}

func (b *base) Used(
	_ context.Context,
	_ extension.ID,
) (
	uint64,
	error,
) {
	used := 0
	for _, entry := range b.entries {
		used += len(entry.Value)
	}
	for _, data := range b.blobs {
		used += len(data)
	}
	return uint64(used), b.failure
}

func (b *base) Check(
	_ string,
	_ []byte,
) error {
	return b.refusal
}

func (b *base) Commit(
	_ context.Context,
	_ extension.ID,
	_ changeset.Changes,
	_ func(write func(native any) error) error,
) error {
	return b.failure
}

func prefixed(
	keys []string,
	prefix string,
) []string {
	keys = slices.DeleteFunc(keys, func(key string) bool { return !strings.HasPrefix(key, prefix) })
	slices.Sort(keys)
	return keys
}

func TestOverlayCountsWhatItHolds(t *testing.T) {
	ctx := context.Background()
	stored := newBase()
	ports := overlay.New(owner, stored.ports()).Ports()
	before, err := ports.Usage.Used(ctx, owner)
	require.NoError(t, err)

	_, err = ports.Writes.Set(ctx, owner, "fresh", []byte("12345"), nil)
	require.NoError(t, err)
	require.NoError(t, ports.Writes.Delete(ctx, owner, "kept", nil))
	require.NoError(t, ports.Puts.PutBlob(ctx, owner, "icon", []byte("1")))
	require.NoError(t, ports.Puts.DeleteBlob(ctx, owner, "old"))
	after, err := ports.Usage.Used(ctx, owner)

	require.NoError(t, err)
	require.Equal(t, before+5-8-7-6, after)
}

func TestOverlayReportsAFailingStore(t *testing.T) {
	ctx := context.Background()
	stored := newBase()
	stored.failure = errors.New("disk")
	ports := overlay.New(owner, stored.ports()).Ports()

	_, usedErr := ports.Usage.Used(ctx, owner)
	_, _, getErr := ports.Entries.Get(ctx, owner, "kept")
	_, listErr := ports.Entries.List(ctx, owner, "")
	_, setErr := ports.Writes.Set(ctx, owner, "kept", nil, nil)
	_, blobsErr := ports.Blobs.ListBlobs(ctx, owner, "")
	putErr := ports.Puts.PutBlob(ctx, owner, "icon", nil)

	for _, err := range []error{usedErr, getErr, listErr, setErr, blobsErr, putErr} {
		require.ErrorIs(t, err, stored.failure)
	}
}

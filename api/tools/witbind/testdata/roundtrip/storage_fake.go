//go:build roundtrip

package roundtrip

import (
	"context"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

type storageFake struct{ v *Verifier }

func (f storageFake) Get(
	_ context.Context,
	key string,
) (
	bindings.Result[*bindings.StorageEntry, bindings.Error],
	error,
) {
	if key == "none" {
		return ok[*bindings.StorageEntry](nil)
	}
	entry := &bindings.StorageEntry{Value: []uint8{1, 2}, Revision: folderRevision}
	return reply(f.v, "storage.get", key, "k", entry)
}

func (f storageFake) Set(
	_ context.Context,
	key string,
	value []uint8,
	ifRevision *uint64,
) (
	bindings.Result[uint64, bindings.Error],
	error,
) {
	got := []any{key, value, ifRevision}
	return reply(f.v, "storage.set", got, []any{"k", []uint8{3}, ptr(uint64(5))}, uint64(6))
}

func (f storageFake) Delete(
	_ context.Context,
	key string,
	ifRevision *uint64,
) (
	bindings.Result[bindings.Unit, bindings.Error],
	error,
) {
	return replyUnit(f.v, "storage.delete", []any{key, ifRevision}, []any{"k", (*uint64)(nil)})
}

func (f storageFake) Batch(
	_ context.Context,
	ops []bindings.StorageOp,
) (
	bindings.Result[bindings.Unit, bindings.Error],
	error,
) {
	want := []bindings.StorageOp{
		bindings.StorageOpSet{Value: bindings.Tuple3[string, []uint8, *uint64]{F0: "a", F1: []uint8{1}, F2: ptr(uint64(2))}},
		bindings.StorageOpDelete{Value: bindings.Tuple2[string, *uint64]{F0: "b"}},
	}
	return replyUnit(f.v, "storage.batch", ops, want)
}

func (f storageFake) List(
	_ context.Context,
	prefix string,
) (
	bindings.Result[[]string, bindings.Error],
	error,
) {
	return reply(f.v, "storage.list", prefix, "p", []string{"a", "b"})
}

func (f storageFake) BlobPut(
	_ context.Context,
	key string,
	data []uint8,
) (
	bindings.Result[bindings.Unit, bindings.Error],
	error,
) {
	return replyUnit(f.v, "storage.blob-put", []any{key, data}, []any{"b", []uint8{9}})
}

func (f storageFake) BlobGet(
	_ context.Context,
	key string,
) (
	bindings.Result[*[]uint8, bindings.Error],
	error,
) {
	if key == "none" {
		return ok[*[]uint8](nil)
	}
	return reply(f.v, "storage.blob-get", key, "b", ptr([]uint8{9}))
}

func (f storageFake) BlobDelete(
	_ context.Context,
	key string,
) (
	bindings.Result[bindings.Unit, bindings.Error],
	error,
) {
	return replyUnit(f.v, "storage.blob-delete", key, "b")
}

func (f storageFake) BlobList(
	_ context.Context,
	prefix string,
) (
	bindings.Result[[]string, bindings.Error],
	error,
) {
	return reply(f.v, "storage.blob-list", prefix, "p", []string{"x"})
}

//go:build roundtrip

package store

import (
	"context"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/fixture"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/verify"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rtstorage "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/storage"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type storageFake struct{ v *verify.Verifier }

func NewStorage(v *verify.Verifier) rtstorage.Host {
	return storageFake{v: v}
}

func (f storageFake) Get(
	_ context.Context,
	key string,
) (
	rtabi.Result[*rtstorage.Entry, rttypes.Error],
	error,
) {
	if key == "none" {
		return verify.Ok[*rtstorage.Entry](nil)
	}
	entry := &rtstorage.Entry{Value: []uint8{1, 2}, Revision: fixture.FolderRevision}
	return verify.Reply(f.v, "storage.get", key, "k", entry)
}

func (f storageFake) Set(
	_ context.Context,
	key string,
	value []uint8,
	ifRevision *uint64,
) (
	rtabi.Result[uint64, rttypes.Error],
	error,
) {
	got := []any{key, value, ifRevision}
	return verify.Reply(f.v, "storage.set", got, []any{"k", []uint8{3}, verify.Ptr(uint64(5))}, uint64(6))
}

func (f storageFake) Delete(
	_ context.Context,
	key string,
	ifRevision *uint64,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return verify.ReplyUnit(f.v, "storage.delete", []any{key, ifRevision}, []any{"k", (*uint64)(nil)})
}

func (f storageFake) Batch(
	_ context.Context,
	ops []rtstorage.Op,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	want := []rtstorage.Op{
		rtstorage.OpSet{Value: rtabi.Tuple3[string, []uint8, *uint64]{F0: "a", F1: []uint8{1}, F2: verify.Ptr(uint64(2))}},
		rtstorage.OpDelete{Value: rtabi.Tuple2[string, *uint64]{F0: "b"}},
	}
	return verify.ReplyUnit(f.v, "storage.batch", ops, want)
}

func (f storageFake) List(
	_ context.Context,
	prefix string,
) (
	rtabi.Result[[]string, rttypes.Error],
	error,
) {
	return verify.Reply(f.v, "storage.list", prefix, "p", []string{"a", "b"})
}

func (f storageFake) BlobPut(
	_ context.Context,
	key string,
	data []uint8,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return verify.ReplyUnit(f.v, "storage.blob-put", []any{key, data}, []any{"b", []uint8{9}})
}

func (f storageFake) BlobGet(
	_ context.Context,
	key string,
) (
	rtabi.Result[*[]uint8, rttypes.Error],
	error,
) {
	if key == "none" {
		return verify.Ok[*[]uint8](nil)
	}
	return verify.Reply(f.v, "storage.blob-get", key, "b", verify.Ptr([]uint8{9}))
}

func (f storageFake) BlobDelete(
	_ context.Context,
	key string,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return verify.ReplyUnit(f.v, "storage.blob-delete", key, "b")
}

func (f storageFake) BlobList(
	_ context.Context,
	prefix string,
) (
	rtabi.Result[[]string, rttypes.Error],
	error,
) {
	return verify.Reply(f.v, "storage.blob-list", prefix, "p", []string{"x"})
}

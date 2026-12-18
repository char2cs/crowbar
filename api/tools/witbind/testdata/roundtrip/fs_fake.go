//go:build roundtrip

package roundtrip

import (
	"context"
	"math"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rtfs "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/fs"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

const (
	readOffset = uint64(1) << 33
	modifiedMs = uint64(1)<<41 | 5
)

type fsFake struct{ v *Verifier }

func fsEntries() []rtfs.Entry {
	return []rtfs.Entry{
		{Name: "a", Dir: true, ModifiedMs: modifiedMs},
		{Name: "b", Size: math.MaxUint64},
	}
}

func (f fsFake) Read(
	_ context.Context,
	path string,
	offset uint64,
	length uint32,
) (
	rtabi.Result[[]uint8, rttypes.Error],
	error,
) {
	got := []any{path, offset, length}
	return reply(f.v, "fs.read", got, []any{"p", readOffset, uint32(64)}, []uint8{1, 2, 3})
}

func (f fsFake) Write(
	_ context.Context,
	path string,
	data []uint8,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return replyUnit(f.v, "fs.write", []any{path, data}, []any{"p", []uint8{4, 5}})
}

func (f fsFake) List(
	_ context.Context,
	path string,
) (
	rtabi.Result[[]rtfs.Entry, rttypes.Error],
	error,
) {
	return reply(f.v, "fs.list", path, "d", fsEntries())
}

func (f fsFake) Stat(
	_ context.Context,
	path string,
) (
	rtabi.Result[rtfs.Entry, rttypes.Error],
	error,
) {
	return reply(f.v, "fs.stat", path, "p", fsEntries()[1])
}

func (f fsFake) Remove(
	_ context.Context,
	path string,
	depth rtfs.Depth,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	if depth == rtfs.DepthSingle {
		return replyUnit(f.v, "fs.remove-single", path, "p")
	}
	return replyUnit(f.v, "fs.remove-tree", path, "p")
}

func (f fsFake) Rename(
	_ context.Context,
	from string,
	to string,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return replyUnit(f.v, "fs.rename", []string{from, to}, []string{"a", "b"})
}

func (f fsFake) Mkdir(
	_ context.Context,
	path string,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return replyUnit(f.v, "fs.mkdir", path, "d")
}

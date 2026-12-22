package diff

import (
	"hash/fnv"
	"testing"
	"unsafe"

	uv "github.com/charmbracelet/ultraviolet"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/emulator"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/line"
)

func backing(s []uv.Cell) uintptr {
	if cap(s) == 0 {
		return 0
	}
	return uintptr(unsafe.Pointer(&s[:1][0]))
}

func allocTestEmu(
	t *testing.T,
) emulator.Emulator {
	t.Helper()
	m, _ := newTestModel(t, 10, 3)
	m.Write([]byte("hello"))
	return vtOf(m).Emulator()
}

func TestSnapshotRowInto_ReusesBackingArray(t *testing.T) {
	emu := allocTestEmu(t)

	first := line.SnapshotRowInto(emu, nil, 10, 0)
	addr := backing(first)
	if addr == 0 {
		t.Fatal("first snapshot allocated nothing")
	}

	second := line.SnapshotRowInto(emu, first, 10, 0)
	if backing(second) != addr {
		t.Error("snapshotRowInto reallocated instead of reusing a large-enough dst")
	}
	if len(second) != 10 {
		t.Errorf("len = %d, want 10", len(second))
	}
}

func TestSnapshotRowInto_ReusesTruncatedRow(t *testing.T) {
	emu := allocTestEmu(t)

	row := line.SnapshotRowInto(emu, nil, 10, 0)
	addr := backing(row)

	refilled := line.SnapshotRowInto(emu, row[:0], 10, 0)
	if backing(refilled) != addr {
		t.Error("a truncated row was not reused — the scroll path will allocate every row, every emit")
	}
	if len(refilled) != 10 {
		t.Fatalf("len = %d, want 10", len(refilled))
	}
	fresh := line.SnapshotRowInto(emu, nil, 10, 0)
	for x := range fresh {
		if !fresh[x].Equal(&refilled[x]) {
			t.Fatalf("reused row differs from a fresh snapshot at x=%d", x)
		}
	}
}

func TestRowEqualsGrid_TruncatedRowForcesRewrite(t *testing.T) {
	emu := allocTestEmu(t)

	row := line.SnapshotRowInto(emu, nil, 10, 0)
	if !rowEqualsGrid(emu, row, 10, 0) {
		t.Fatal("a fresh snapshot should compare equal to its own row")
	}
	if rowEqualsGrid(emu, row[:0], 10, 0) {
		t.Error("a truncated row must NOT compare equal — it is the forced-rewrite marker")
	}
	if rowEqualsGrid(emu, nil, 10, 0) {
		t.Error("a nil row must NOT compare equal")
	}
}

func TestSnapshotRowInto_GrowsWhenDstTooSmall(t *testing.T) {
	emu := allocTestEmu(t)

	got := line.SnapshotRowInto(emu, make([]uv.Cell, 0, 4), 10, 0)
	if len(got) != 10 {
		t.Fatalf("len = %d, want 10", len(got))
	}
	fresh := line.SnapshotRowInto(emu, nil, 10, 0)
	for x := range fresh {
		if !fresh[x].Equal(&got[x]) {
			t.Fatalf("grown row differs from a fresh snapshot at x=%d", x)
		}
	}
}

func TestFnv64aMatchesStandardFNV1a(t *testing.T) {
	tests := []struct {
		name string
		data []byte
	}{
		{name: "empty", data: nil},
		{name: "ascii", data: []byte("hello world")},
		{name: "binary", data: []byte{0x00, 0xff, 0x1b, 0x7f}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assertFnvMatches(t, tt.data) })
	}
}

func assertFnvMatches(
	t *testing.T,
	data []byte,
) {
	t.Helper()
	std := fnv.New64a()
	if _, err := std.Write(data); err != nil {
		t.Fatalf("std fnv write: %v", err)
	}
	if got, want := fnv64a(data), std.Sum64(); got != want {
		t.Fatalf("fnv64a = %d, want %d", got, want)
	}
}

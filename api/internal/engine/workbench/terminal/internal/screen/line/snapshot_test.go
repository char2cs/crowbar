package line

import (
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/vt"
	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/emulator"
)

func TestCellOrEmpty(t *testing.T) {
	filled := uv.Cell{Content: "x", Width: 1}
	tests := []struct {
		name string
		in   *uv.Cell
		want uv.Cell
	}{
		{name: "nil is the empty cell", in: nil, want: uv.EmptyCell},
		{name: "a cell is returned by value", in: &filled, want: filled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, CellOrEmpty(tt.in)) })
	}
}

func TestSnapshotRowInto(t *testing.T) {
	tests := []struct {
		name     string
		dst      []uv.Cell
		checkCap func(t *testing.T, got []uv.Cell)
	}{
		{name: "allocates when the destination is too small", dst: nil, checkCap: ignoreCap},
		{name: "reuses a large enough destination", dst: make([]uv.Cell, 0, 8), checkCap: reusedCap},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			emu := emulator.NewVT(4, 2, vt.Callbacks{}, 0)
			t.Cleanup(emu.Close)
			emu.Write([]byte("ab"))

			got := SnapshotRowInto(emu, tt.dst, 4, 0)

			assert.Len(t, got, 4)
			assert.Equal(t, "a", got[0].Content)
			assert.Equal(t, "b", got[1].Content)
			assert.Equal(t, uv.EmptyCell, got[2])
			tt.checkCap(t, got)
		})
	}
}

func ignoreCap(
	_ *testing.T,
	_ []uv.Cell,
) {
}

func reusedCap(
	t *testing.T,
	got []uv.Cell,
) {
	t.Helper()
	assert.Equal(t, 8, cap(got))
}

package emulator

import (
	"image/color"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
)

func TestEmulatorOfRoutesEveryRole(t *testing.T) {
	tests := []struct {
		name string
		cols int
		rows int
	}{
		{name: "standard", cols: 80, rows: 24},
		{name: "narrow", cols: 10, rows: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assertEmulatorRoles(t, tt.cols, tt.rows) })
	}
}

func assertEmulatorRoles(
	t *testing.T,
	cols int,
	rows int,
) {
	t.Helper()
	fake := &fakeEmu{cols: cols, rows: rows}
	emu := Of(fake)
	emu.Resize(cols+1, rows+1)
	emu.Close()
	if emu.Width() != cols+1 || emu.Height() != rows+1 {
		t.Fatalf("size = %dx%d, want %dx%d", emu.Width(), emu.Height(), cols+1, rows+1)
	}
	if fake.closed != 1 {
		t.Fatalf("closed = %d, want 1", fake.closed)
	}
}

type fakeEmu struct {
	cols   int
	rows   int
	closed int
}

func (f *fakeEmu) Write(p []byte) {}

func (f *fakeEmu) Resize(
	cols int,
	rows int,
) {
	f.cols, f.rows = cols, rows
}
func (f *fakeEmu) Width() int  { return f.cols }
func (f *fakeEmu) Height() int { return f.rows }
func (f *fakeEmu) CellAt(
	x int,
	y int,
) *uv.Cell {
	return nil
}
func (f *fakeEmu) CursorPosition() uv.Position { return uv.Pos(0, 0) }
func (f *fakeEmu) IsAltScreen() bool           { return false }
func (f *fakeEmu) ScrollbackLen() int          { return 0 }
func (f *fakeEmu) ScrollbackLine(y int) uv.Line {
	return nil
}
func (f *fakeEmu) RowWrapped(int) bool                   { return false }
func (f *fakeEmu) ScrollbackRowWrapped(int) bool         { return false }
func (f *fakeEmu) Close()                                { f.closed++ }
func (f *fakeEmu) SetResponseSink(func(p []byte))        {}
func (f *fakeEmu) SetDefaultBackgroundColor(color.Color) {}
func (f *fakeEmu) SetDefaultForegroundColor(color.Color) {}

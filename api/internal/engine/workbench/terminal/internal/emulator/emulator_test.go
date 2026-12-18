package emulator

import "testing"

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
	emu := emulatorOf(fake)
	emu.Resize(cols+1, rows+1)
	emu.Close()
	if emu.Width() != cols+1 || emu.Height() != rows+1 {
		t.Fatalf("size = %dx%d, want %dx%d", emu.Width(), emu.Height(), cols+1, rows+1)
	}
	if fake.closed != 1 {
		t.Fatalf("closed = %d, want 1", fake.closed)
	}
}

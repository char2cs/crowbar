package vtscreen

import "testing"

type headerWant struct {
	cols       int
	rows       int
	scrollback int
}

func TestNew(t *testing.T) {
	tests := []struct {
		name string
		want headerWant
	}{
		{name: "standard", want: headerWant{cols: 80, rows: 24, scrollback: 500}},
		{name: "narrow", want: headerWant{cols: 20, rows: 5, scrollback: 10}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assertNewHeader(t, tt.want) })
	}
}

func assertNewHeader(
	t *testing.T,
	want headerWant,
) {
	t.Helper()
	m := New(want.cols, want.rows, want.scrollback)
	defer m.Close()
	cols, rows, alt, scrollback := m.HeaderState()
	got := headerWant{cols: cols, rows: rows, scrollback: scrollback}
	if got != want || alt {
		t.Fatalf("HeaderState = %+v alt=%v, want %+v", got, alt, want)
	}
}

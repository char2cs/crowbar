package model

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
	m, s := New(want.cols, want.rows, want.scrollback)
	defer m.Close()
	if s == nil {
		t.Fatal("New returned a nil serializer")
	}
	cols, rows, alt, scrollback := m.HeaderState()
	got := headerWant{cols: cols, rows: rows, scrollback: scrollback}
	if got != want || alt {
		t.Fatalf("HeaderState = %+v alt=%v, want %+v", got, alt, want)
	}
	if m.Cols() != want.cols || m.Rows() != want.rows {
		t.Fatalf("size = %dx%d, want %dx%d", m.Cols(), m.Rows(), want.cols, want.rows)
	}
}

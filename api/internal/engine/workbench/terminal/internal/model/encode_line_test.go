package model

import (
	"image/color"
	"strings"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

func TestEncodeTrimmedLine(t *testing.T) {
	tests := []struct {
		name  string
		cells []uv.Cell
		width int
		want  string
	}{
		{"trailing blanks trimmed", []uv.Cell{{Content: "a", Width: 1}, uv.EmptyCell, uv.EmptyCell}, 3, "a"},
		{"wide cell skips continuation", []uv.Cell{{Content: "世", Width: 2}, {Content: "", Width: 0}, {Content: "x", Width: 1}}, 3, "世x"},
		{"width exceeds cells", []uv.Cell{{Content: "a", Width: 1}}, 10, "a"},
		{"empty row", nil, 5, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assertTrimmedLine(t, tt.cells, tt.width, tt.want) })
	}
}

func assertTrimmedLine(
	t *testing.T,
	cells []uv.Cell,
	width int,
	want string,
) {
	t.Helper()
	if got := encodeTrimmedLine(cells, width); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestAppendLine(t *testing.T) {
	tests := []struct {
		name    string
		cells   []uv.Cell
		width   int
		want    string
		wantEnd int
	}{
		{"blanks kept", []uv.Cell{{Content: "a", Width: 1}, uv.EmptyCell, uv.EmptyCell}, 3, "a  ", 3},
		{"empty content becomes space", []uv.Cell{{Content: "a", Width: 1}, {Content: "", Width: 1}}, 2, "a ", 2},
		{"width clamped to cells", []uv.Cell{{Content: "a", Width: 1}}, 9, "a", 1},
		{"wide cell advances two", []uv.Cell{{Content: "世", Width: 2}, {Width: 0}}, 2, "世", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assertAppendLine(t, tt.cells, tt.width, tt.want, tt.wantEnd) })
	}
}

func assertAppendLine(
	t *testing.T,
	cells []uv.Cell,
	width int,
	want string,
	wantEnd int,
) {
	t.Helper()
	got, end := appendLine(nil, cells, width)
	if string(got) != want || end != wantEnd {
		t.Fatalf("got %q end %d, want %q end %d", got, end, want, wantEnd)
	}
}

func TestAppendTrimmedLineResetsStyledPen(t *testing.T) {
	red := uv.Style{Fg: color.RGBA{R: 0xff, A: 0xff}}
	got, _ := appendTrimmedLine(nil, []uv.Cell{{Content: "Z", Width: 1, Style: red}}, 1)
	if !strings.HasSuffix(string(got), ansi.ResetStyle) || !strings.Contains(string(got), "Z") {
		t.Fatalf("styled row %q lost content or pen reset", got)
	}
}

func TestCellBlank(t *testing.T) {
	red := uv.Style{Fg: color.RGBA{R: 0xff, A: 0xff}}
	blank := map[string]uv.Cell{
		"space":         {Content: " ", Width: 1},
		"empty content": {Content: "", Width: 0},
	}
	for name, cell := range blank {
		t.Run(name, func(t *testing.T) { requireBlank(t, cell) })
	}
	notBlank := map[string]uv.Cell{
		"glyph":        {Content: "x", Width: 1},
		"styled space": {Content: " ", Width: 1, Style: red},
		"linked space": {Content: " ", Width: 1, Link: uv.Link{URL: "u"}},
	}
	for name, cell := range notBlank {
		t.Run(name, func(t *testing.T) { requireNotBlank(t, cell) })
	}
}

func requireBlank(
	t *testing.T,
	cell uv.Cell,
) {
	t.Helper()
	if !cellBlank(&cell) {
		t.Fatalf("cellBlank(%+v) = false, want true", cell)
	}
}

func requireNotBlank(
	t *testing.T,
	cell uv.Cell,
) {
	t.Helper()
	if cellBlank(&cell) {
		t.Fatalf("cellBlank(%+v) = true, want false", cell)
	}
}

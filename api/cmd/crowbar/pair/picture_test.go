package pair

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	colorStart = "\x1b[38;5;16;48;5;231m"
	colorEnd   = "\x1b[0m"
)

type drawingCase struct {
	name   string
	draw   func([]string) string
	prefix string
	suffix string
	dark   map[rune][2]byte
}

func TestDrawings(t *testing.T) {
	cases := []drawingCase{
		{
			name:   "in color dark is ink on a white ground",
			draw:   inColor,
			prefix: colorStart,
			suffix: colorEnd,
			dark:   map[rune][2]byte{' ': {'0', '0'}, '▄': {'0', '1'}, '▀': {'1', '0'}, '█': {'1', '1'}},
		},
		{
			name: "without color light is ink, for a dark terminal",
			draw: inBlocks,
			dark: map[rune][2]byte{'█': {'0', '0'}, '▀': {'0', '1'}, '▄': {'1', '0'}, ' ': {'1', '1'}},
		},
	}
	rows := []string{"101", "011", "110"}
	want := []string{
		"00000000000", "00000000000", "00000000000", "00000000000",
		"00001010000", "00000110000", "00001100000",
		"00000000000", "00000000000", "00000000000", "00000000000", "00000000000",
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, want, modules(t, tt, tt.draw(rows)))
		})
	}
}

func modules(
	t *testing.T,
	tt drawingCase,
	drawn string,
) (
	rows []string,
) {
	t.Helper()
	for _, line := range strings.Split(strings.TrimSuffix(drawn, "\n"), "\n") {
		rows = append(rows, halves(t, tt, line)...)
	}
	return rows
}

func halves(
	t *testing.T,
	tt drawingCase,
	line string,
) []string {
	t.Helper()
	require.True(t, strings.HasPrefix(line, tt.prefix) && strings.HasSuffix(line, tt.suffix), "%q", line)
	var top, bottom strings.Builder
	for _, glyph := range strings.TrimSuffix(strings.TrimPrefix(line, tt.prefix), tt.suffix) {
		pair, known := tt.dark[glyph]
		require.True(t, known, "%q", glyph)
		top.WriteByte(pair[0])
		bottom.WriteByte(pair[1])
	}
	return []string{top.String(), bottom.String()}
}

func TestColumnsOfWhatIsNoTerminalAreNone(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "out")
	require.NoError(t, err)
	t.Cleanup(func() { _ = file.Close() })

	assert.Zero(t, columnsOf(file))
}

func TestDrawingFollowsNoColor(t *testing.T) {
	cases := []struct {
		name    string
		noColor string
		colored bool
	}{
		{name: "unset draws in color", colored: true},
		{name: "set draws with blocks alone", noColor: "1"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("NO_COLOR", tt.noColor)

			drawn := drawingFor(os.Getenv)([]string{"1"})

			assert.Equal(t, tt.colored, strings.Contains(drawn, colorStart))
		})
	}
}

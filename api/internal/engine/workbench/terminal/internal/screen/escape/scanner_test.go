package escape_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/decmode"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/escape"
)

func TestScanner_Scan(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantRegion bool
		wantTop    int
		wantBottom int
		wantTitle  string
		wantG0     byte
	}{
		{name: "region set", input: "\x1b[2;5r", wantRegion: true, wantTop: 2, wantBottom: 5, wantG0: decmode.CharsetASCII},
		{name: "region reset by RIS", input: "\x1b[2;5r\x1bc", wantG0: decmode.CharsetASCII},
		{name: "title via BEL", input: "\x1b]2;hello\x07", wantTitle: "hello", wantG0: decmode.CharsetASCII},
		{name: "charset designation", input: "\x1b(0", wantG0: '0'},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := decmode.New()
			escape.NewScanner(&state, rows24).Scan([]byte(tt.input))
			assert.Equal(t, tt.wantRegion, state.ScrollRegionSet)
			assert.Equal(t, tt.wantTop, state.ScrollTop)
			assert.Equal(t, tt.wantBottom, state.ScrollBottom)
			assert.Equal(t, tt.wantTitle, state.Title)
			assert.Equal(t, tt.wantG0, state.G0)
		})
	}
}

func TestScanner_Reset(t *testing.T) {
	state := decmode.New()
	scanner := escape.NewScanner(&state, rows24)
	scanner.Scan([]byte("\x1b[2;"))
	scanner.Reset()
	scanner.Scan([]byte("5r"))
	assert.False(t, state.ScrollRegionSet)
}

func rows24() int {
	return 24
}

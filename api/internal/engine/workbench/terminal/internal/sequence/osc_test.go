package sequence

import (
	"image/color"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFormatColor(t *testing.T) {
	assert.Equal(t, "rgb:ffff/0000/8080", FormatColor(color.RGBA{R: 0xff, G: 0x00, B: 0x80, A: 0xff}))
}

func TestOSCTitleAndColor(t *testing.T) {
	assert.Equal(t, "\x1b]2;hi\x1b\\", OSCTitle(OSCCodeTitle, "hi"))
	assert.Equal(t, "\x1b]10;rgb:ffff/0000/0000\x1b\\", OSCColor(OSCCodeForeground, color.RGBA{R: 0xff, A: 0xff}))
}

func TestSanitizeOSCText(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "drop esc", in: "ab\x1bc", want: "abc"},
		{name: "drop bel", in: "a\x07b", want: "ab"},
		{name: "drop del", in: "a\x7fb", want: "ab"},
		{name: "drop c1", in: "a\u009cb", want: "ab"},
		{name: "keep utf8", in: "héllo", want: "héllo"},
		{name: "invalid utf8 byte dropped", in: string([]byte{0xff, 'a'}), want: "a"},
		{name: "truncated multibyte lead dropped", in: string([]byte{0xe2, 'a'}), want: "a"},
		{name: "genuine replacement char kept", in: "�a", want: "�a"},
		{name: "caps at max runes", in: strings.Repeat("x", maxOSCTextRunes+50), want: strings.Repeat("x", maxOSCTextRunes)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, SanitizeOSCText(tt.in)) })
	}
}

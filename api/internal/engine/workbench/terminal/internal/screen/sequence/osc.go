package sequence

import (
	"fmt"
	"image/color"
	"unicode/utf8"
)

const (
	OSCCodeIconAndTitle = 0
	OSCCodeIcon         = 1
	OSCCodeTitle        = 2
	OSCCodeForeground   = 10
	OSCCodeBackground   = 11
	OSCCodeCursorColor  = 12
)

const (
	maxOSCTextRunes   = 256
	asciiDelete       = 0x7f
	c1ControlFirst    = 0x80
	c1ControlLast     = 0x9f
	asciiPrintableMin = 0x20
)

func OSCTitle(
	code int,
	sanitized string,
) string {
	return fmt.Sprintf("\x1b]%d;%s\x1b\\", code, sanitized)
}

func OSCColor(
	code int,
	c color.Color,
) string {
	return fmt.Sprintf("\x1b]%d;%s\x1b\\", code, FormatColor(c))
}

func FormatColor(
	c color.Color,
) string {
	r, g, bl, _ := c.RGBA()
	return fmt.Sprintf("rgb:%04x/%04x/%04x", r, g, bl)
}

func SanitizeOSCText(
	s string,
) string {
	out := make([]rune, 0, len(s))
	for i := 0; i < len(s) && len(out) < maxOSCTextRunes; {
		r, size := utf8.DecodeRuneInString(s[i:])
		i += size
		if printableOSCRune(r, size) {
			out = append(out, r)
		}
	}
	return string(out)
}

func printableOSCRune(
	r rune,
	size int,
) bool {
	if r == utf8.RuneError && size == 1 {
		return false
	}
	isControl := r < asciiPrintableMin || r == asciiDelete
	isC1 := r >= c1ControlFirst && r <= c1ControlLast
	return !isControl && !isC1
}

package palette

import (
	"encoding/hex"
	"image/color"
)

const (
	hexPrefix   = '#'
	shortHexLen = 3
	rgbHexLen   = 6
	rgbaHexLen  = 8
	opaque      = 0xff
)

func expandShortHex(
	digits string,
) string {
	if len(digits) != shortHexLen {
		return digits
	}
	return string([]byte{digits[0], digits[0], digits[1], digits[1], digits[2], digits[2]})
}

func ParseHex(
	text string,
) color.Color {
	if text == "" || text[0] != hexPrefix {
		return nil
	}
	digits := expandShortHex(text[1:])
	if len(digits) != rgbHexLen && len(digits) != rgbaHexLen {
		return nil
	}
	channels, err := hex.DecodeString(digits[:rgbHexLen])
	if err != nil {
		return nil
	}
	return color.RGBA{R: channels[0], G: channels[1], B: channels[2], A: opaque}
}

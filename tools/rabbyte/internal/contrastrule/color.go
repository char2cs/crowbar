package contrastrule

import (
	"math"
	"strconv"
	"strings"
)

const (
	hexPrefix       = "#"
	oklchOpen       = "oklch("
	oklchClose      = ")"
	alphaSeparator  = "/"
	percentSign     = "%"
	percentScale    = 100
	shortHexLength  = 3
	longHexLength   = 6
	alphaHexLength  = 8
	hexBase         = 16
	channelBits     = 8
	redShift        = 16
	greenShift      = 8
	byteMax         = 255
	oklchFields     = 3
	darkCutoff      = 0.03928
	darkSlope       = 12.92
	lightOffset     = 0.055
	lightScale      = 1.055
	lightExponent   = 2.4
	redWeight       = 0.2126
	greenWeight     = 0.7152
	blueWeight      = 0.0722
	contrastPadding = 0.05
)

type color struct {
	red   int
	green int
	blue  int
}

func parseColor(text string) (
	parsed color,
	found bool,
) {
	lowered := strings.ToLower(strings.TrimSpace(text))
	if digits, isHex := strings.CutPrefix(lowered, hexPrefix); isHex {
		return parseHex(digits)
	}
	if body, isOklch := strings.CutPrefix(lowered, oklchOpen); isOklch {
		return parseOklch(body)
	}
	return color{}, false
}

func parseHex(digits string) (
	parsed color,
	found bool,
) {
	if len(digits) == shortHexLength {
		digits = doubled(digits)
	}
	if len(digits) != longHexLength && len(digits) != alphaHexLength {
		return color{}, false
	}
	value, err := strconv.ParseUint(digits[:longHexLength], hexBase, channelBits*shortHexLength)
	if err != nil {
		return color{}, false
	}
	return color{
		red:   int(value >> redShift & byteMax),
		green: int(value >> greenShift & byteMax),
		blue:  int(value & byteMax),
	}, true
}

func doubled(digits string) string {
	var expanded strings.Builder
	for _, digit := range digits {
		expanded.WriteRune(digit)
		expanded.WriteRune(digit)
	}
	return expanded.String()
}

func parseOklch(body string) (
	parsed color,
	found bool,
) {
	inner, closed := strings.CutSuffix(body, oklchClose)
	if !closed {
		return color{}, false
	}
	channels, _, _ := strings.Cut(inner, alphaSeparator)
	fields := strings.Fields(channels)
	if len(fields) != oklchFields {
		return color{}, false
	}
	lightness, lightnessOK := parseLightness(fields[0])
	chroma, chromaOK := parseNumber(fields[1])
	hue, hueOK := parseNumber(fields[2])
	readable := lightnessOK && chromaOK && hueOK
	if !readable {
		return color{}, false
	}
	return oklchColor(lightness, chroma, hue), true
}

func parseLightness(field string) (
	lightness float64,
	found bool,
) {
	number, isPercent := strings.CutSuffix(field, percentSign)
	lightness, found = parseNumber(number)
	if isPercent {
		lightness /= percentScale
	}
	return lightness, found
}

func parseNumber(field string) (
	number float64,
	found bool,
) {
	number, err := strconv.ParseFloat(field, 64)
	return number, err == nil
}

func (shade color) luminance() float64 {
	return redWeight*linearChannel(shade.red) + greenWeight*linearChannel(shade.green) + blueWeight*linearChannel(shade.blue)
}

func linearChannel(value int) float64 {
	scaled := float64(value) / byteMax
	if scaled <= darkCutoff {
		return scaled / darkSlope
	}
	return math.Pow((scaled+lightOffset)/lightScale, lightExponent)
}

func (shade color) contrast(other color) float64 {
	high, low := shade.luminance(), other.luminance()
	if low > high {
		high, low = low, high
	}
	return (high + contrastPadding) / (low + contrastPadding)
}

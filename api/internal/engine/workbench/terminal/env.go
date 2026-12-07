package terminal

import (
	"encoding/hex"
	"image/color"
	"os"
	"runtime"
	"slices"
	"strings"
)

const (
	termKey        = "TERM"
	termValue      = "xterm-256color"
	colorTermKey   = "COLORTERM"
	colorTermValue = "truecolor"
	langKey        = "LANG"
	localeAllKey   = "LC_ALL"
	localeCTypeKey = "LC_CTYPE"
	darwinLocale   = "en_US.UTF-8"
	defaultLocale  = "C.UTF-8"
	darwinOS       = "darwin"
	hexPrefix      = '#'
	shortHexLen    = 3
	rgbHexLen      = 6
	rgbaHexLen     = 8
	opaque         = 0xff
)

func assignment(
	key string,
	value string,
) string {
	return key + "=" + value
}

func hasKey(
	env []string,
	key string,
) bool {
	return slices.ContainsFunc(env, func(entry string) bool {
		return strings.HasPrefix(entry, key+"=")
	})
}

func hasLocale(
	env []string,
) bool {
	return slices.ContainsFunc(env, func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		return slices.Contains([]string{langKey, localeAllKey, localeCTypeKey}, key)
	})
}

func fallbackLocale(
	env []string,
	goos string,
) string {
	if hasLocale(env) {
		return ""
	}
	if goos == darwinOS {
		return darwinLocale
	}
	return defaultLocale
}

func ptyEnv() []string {
	base := os.Environ()
	kept := slices.DeleteFunc(slices.Clone(base), func(entry string) bool {
		return strings.HasPrefix(entry, termKey+"=") || strings.HasPrefix(entry, colorTermKey+"=")
	})
	kept = append(kept, assignment(termKey, termValue), assignment(colorTermKey, colorTermValue))
	if lang := fallbackLocale(base, runtime.GOOS); lang != "" {
		kept = append(kept, assignment(langKey, lang))
	}
	return kept
}

func withTerminalDefaults(
	env []string,
) []string {
	if !hasKey(env, termKey) {
		env = append(env, assignment(termKey, termValue))
	}
	if !hasKey(env, colorTermKey) {
		env = append(env, assignment(colorTermKey, colorTermValue))
	}
	if lang := fallbackLocale(env, runtime.GOOS); lang != "" {
		env = append(env, assignment(langKey, lang))
	}
	return env
}

func expandShortHex(
	digits string,
) string {
	if len(digits) != shortHexLen {
		return digits
	}
	return string([]byte{digits[0], digits[0], digits[1], digits[1], digits[2], digits[2]})
}

func parseHexColor(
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

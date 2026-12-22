package spec

import (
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

func Pty() []string {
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

func WithDefaults(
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

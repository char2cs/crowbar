package hide

import (
	"encoding/base64"
	"slices"
	"strings"
)

const (
	shortestForm  = 4
	groupBytes    = 3
	bitsPerByte   = 8
	bitsPerSymbol = 6
	padding       = "="
)

func patternsOf(
	values []string,
) (
	patterns []pattern,
) {
	for _, value := range values {
		patterns = append(patterns, formsOf(value)...)
	}
	return patterns
}

func formsOf(
	value string,
) (
	forms []pattern,
) {
	if value == "" {
		return nil
	}
	forms = []pattern{pattern(value)}
	for _, encoding := range []*base64.Encoding{base64.StdEncoding, base64.URLEncoding} {
		forms = append(forms, encodedForms(encoding, value)...)
	}
	return forms
}

func encodedForms(
	encoding *base64.Encoding,
	value string,
) (
	forms []pattern,
) {
	whole := encoding.EncodeToString([]byte(value))
	candidates := []string{whole, strings.TrimRight(whole, padding)}
	for shift := range groupBytes {
		candidates = append(candidates, inside(encoding, value, shift))
	}
	for _, candidate := range slices.Compact(candidates) {
		if len(candidate) >= shortestForm {
			forms = append(forms, pattern(candidate))
		}
	}
	return forms
}

func inside(
	encoding *base64.Encoding,
	value string,
	shift int,
) (
	symbols string,
) {
	encoded := encoding.EncodeToString(append(make([]byte, shift), value...))
	first := (shift*bitsPerByte + bitsPerSymbol - 1) / bitsPerSymbol
	last := (shift + len(value)) * bitsPerByte / bitsPerSymbol
	return encoded[first:max(first, last)]
}

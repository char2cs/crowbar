package tool

import (
	"strings"
	"unicode"
)

const (
	bidiEmbeddingStart = 0x202A
	bidiEmbeddingEnd   = 0x202E
	bidiIsolateStart   = 0x2066
	bidiIsolateEnd     = 0x2069
	tagStart           = 0xE0000
	tagEnd             = 0xE007F
)

func Sanitise(text string) string {
	return strings.Map(keepRune, text)
}

func keepRune(r rune) rune {
	if isStripped(r) {
		return -1
	}
	return r
}

func isStripped(r rune) bool {
	return isControl(r) || isBidiOverride(r) || isTag(r)
}

func isControl(r rune) bool {
	return unicode.IsControl(r) && r != '\n' && r != '\t'
}

func isBidiOverride(r rune) bool {
	embedding := r >= bidiEmbeddingStart && r <= bidiEmbeddingEnd
	isolate := r >= bidiIsolateStart && r <= bidiIsolateEnd
	return embedding || isolate
}

func isTag(r rune) bool {
	return r >= tagStart && r <= tagEnd
}

package composer

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

const (
	pasteStart = "\x1b[200~"
	pasteEnd   = "\x1b[201~"
)

func CanType(
	d *mapping.AliasDescriptor,
	text string,
) bool {
	typing, declared := Typing(d)
	if !declared || typing.Input != mapping.AliasDescriptorInputPaste {
		return false
	}
	if strings.ContainsFunc(text, isKeyControl) {
		return false
	}
	if slices.ContainsFunc(typing.SkipSuffixes, hasSuffixOf(text)) {
		return false
	}
	return !slices.ContainsFunc(typing.SkipPrefixes, hasPrefixOf(text))
}

func Write(
	d *mapping.AliasDescriptor,
	text string,
) (
	write []byte,
	ok bool,
) {
	if !CanType(d, text) {
		return nil, false
	}
	typing, _ := Typing(d)
	return []byte(pasteStart + text + pasteEnd + typing.Submit), true
}

func hasSuffixOf(
	text string,
) func(string) bool {
	return func(
		suffix string,
	) bool {
		return strings.HasSuffix(text, suffix)
	}
}

func hasPrefixOf(
	text string,
) func(string) bool {
	return func(
		prefix string,
	) bool {
		return strings.HasPrefix(text, prefix)
	}
}

func isKeyControl(
	r rune,
) bool {
	return r != '\n' && (r < 0x20 || (r >= 0x7f && r <= 0x9f))
}

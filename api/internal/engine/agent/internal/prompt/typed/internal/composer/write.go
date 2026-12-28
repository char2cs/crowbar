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
	if strings.ContainsFunc(text, isKeyControl) || strings.Contains(text, "\t") {
		return false
	}
	return !startsSkipped(typing, text) && !endsSkipped(typing, text)
}

func Literal(
	d *mapping.AliasDescriptor,
	text string,
) (
	literal string,
	ok bool,
) {
	typing, declared := Typing(d)
	if !declared || typing.Input != mapping.AliasDescriptorInputPaste {
		return "", false
	}
	literal, opening := text, false
	for _, rule := range typing.Literal {
		if rule.Match.Matches(text) {
			literal, opening = rule.Before+literal+rule.After, opening || rule.Match.Anchored()
		}
	}
	skipped := !opening && startsSkipped(typing, literal)
	if skipped || endsSkipped(typing, literal) {
		return "", false
	}
	return literal, !strings.ContainsFunc(text, isKeyControl)
}

func Paste(
	text string,
) []byte {
	return []byte(pasteStart + text + pasteEnd)
}

func Submit(
	d *mapping.AliasDescriptor,
) []byte {
	typing, declared := Typing(d)
	if !declared {
		return nil
	}
	return []byte(typing.Submit)
}

func startsSkipped(
	typing *mapping.AliasDescriptorPromptTypeSpec,
	text string,
) bool {
	return slices.ContainsFunc(typing.SkipPrefixes, func(prefix string) bool {
		return strings.HasPrefix(text, prefix)
	})
}

func endsSkipped(
	typing *mapping.AliasDescriptorPromptTypeSpec,
	text string,
) bool {
	return slices.ContainsFunc(typing.SkipSuffixes, func(suffix string) bool {
		return strings.HasSuffix(text, suffix)
	})
}

func isKeyControl(
	r rune,
) bool {
	return r != '\n' && r != '\t' && (r < 0x20 || (r >= 0x7f && r <= 0x9f))
}

package prompt

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"

	"github.com/rivo/uniseg"
)

const (
	pasteStart = "\x1b[200~"
	pasteEnd   = "\x1b[201~"
	ghostFaint = "faint"
)

func promptType(
	d *mapping.AliasDescriptor,
) (
	*mapping.AliasDescriptorPromptTypeSpec,
	bool,
) {
	submit := d.Presentation.PromptSubmit
	if submit == nil || submit.Type == nil {
		return nil, false
	}
	return submit.Type, true
}

func canType(
	d *mapping.AliasDescriptor,
	text string,
) bool {
	typing, declared := promptType(d)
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

func typeWrite(
	d *mapping.AliasDescriptor,
	text string,
) (
	write []byte,
	ok bool,
) {
	if !canType(d, text) {
		return nil, false
	}
	typing, _ := promptType(d)
	return []byte(pasteStart + text + pasteEnd + typing.Submit), true
}

func composerEmpty(
	d *mapping.AliasDescriptor,
	screen Screen,
) bool {
	typing, declared := promptType(d)
	if !declared {
		return false
	}
	rows := strings.Split(screen.Text, "\n")
	if screen.CursorRow < 0 || screen.CursorRow >= len(rows) {
		return false
	}
	prefix := typing.Composer.RowPrefix
	row := rows[screen.CursorRow]
	if !strings.HasPrefix(row, prefix) || screen.CursorCol != uniseg.StringWidth(prefix) {
		return false
	}
	rest := row[len(prefix):]
	if typing.Composer.Ghost == ghostFaint {
		return restIsFaint(rest, screen)
	}
	return strings.TrimSpace(rest) == ""
}

func restIsFaint(
	rest string,
	screen Screen,
) bool {
	col := screen.CursorCol
	var faint []bool
	if screen.CursorRow < len(screen.Faint) {
		faint = screen.Faint[screen.CursorRow]
	}
	for graphemes := uniseg.NewGraphemes(rest); graphemes.Next(); col += graphemes.Width() {
		if strings.TrimSpace(graphemes.Str()) == "" {
			continue
		}
		if col >= len(faint) || !faint[col] {
			return false
		}
	}
	return true
}

func isKeyControl(
	r rune,
) bool {
	return r != '\n' && (r < 0x20 || (r >= 0x7f && r <= 0x9f))
}

package prompt

import (
	"slices"
	"strings"

	"github.com/rivo/uniseg"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	pasteStart = "\x1b[200~"
	pasteEnd   = "\x1b[201~"
	ghostFaint = "faint"
)

func promptType(
	d *descriptor.Descriptor,
) (
	*descriptor.PromptTypeSpec,
	bool,
) {
	submit := d.Presentation.PromptSubmit
	if submit == nil || submit.Type == nil {
		return nil, false
	}
	return submit.Type, true
}

func canType(
	d *descriptor.Descriptor,
	text string,
) bool {
	typing, declared := promptType(d)
	if !declared || typing.Input != descriptor.InputPaste || strings.ContainsFunc(text, isKeyControl) {
		return false
	}
	if slices.ContainsFunc(typing.SkipSuffixes, func(suffix string) bool { return strings.HasSuffix(text, suffix) }) {
		return false
	}
	return !slices.ContainsFunc(typing.SkipPrefixes, func(prefix string) bool { return strings.HasPrefix(text, prefix) })
}

func typeWrite(
	d *descriptor.Descriptor,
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
	d *descriptor.Descriptor,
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
	var faint []bool
	if screen.CursorRow < len(screen.Faint) {
		faint = screen.Faint[screen.CursorRow]
	}
	return restIsGhost(row[len(prefix):], screen.CursorCol, faint, typing.Composer.Ghost == ghostFaint)
}

func restIsGhost(
	rest string,
	col int,
	faint []bool,
	faintGhost bool,
) bool {
	for graphemes := uniseg.NewGraphemes(rest); graphemes.Next(); col += graphemes.Width() {
		if strings.TrimSpace(graphemes.Str()) == "" {
			continue
		}
		if !faintGhost || col >= len(faint) || !faint[col] {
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

package agents

import (
	"slices"
	"strings"

	"github.com/rivo/uniseg"

	"github.com/char2cs/crowbar/api/internal/engine/agents/internal/spec"
)

func (a *agent) PromptType() (PromptTyping, bool) {
	ps := a.spec.Presentation.PromptSubmit
	if ps == nil || ps.Type == nil {
		return PromptTyping{}, false
	}
	return PromptTyping{
		Input:             ps.Type.Input,
		Submit:            ps.Type.Submit,
		Interrupt:         ps.Type.Interrupt,
		AcceptsDuring:     slices.Clone(ps.Type.AcceptsDuring),
		ComposerRowPrefix: ps.Type.Composer.RowPrefix,
		ComposerGhost:     ps.Type.Composer.Ghost,
		SkipPrefixes:      slices.Clone(ps.Type.SkipPrefixes),
		SkipSuffixes:      slices.Clone(ps.Type.SkipSuffixes),
	}, true
}

func (a *agent) CanType(text string) bool {
	typing, ok := a.PromptType()
	if !ok || typing.Input != spec.InputPaste || strings.ContainsFunc(text, isKeyControl) {
		return false
	}
	if slices.ContainsFunc(typing.SkipSuffixes, func(suffix string) bool { return strings.HasSuffix(text, suffix) }) {
		return false
	}
	return !slices.ContainsFunc(typing.SkipPrefixes, func(prefix string) bool {
		return strings.HasPrefix(text, prefix)
	})
}

type ComposerScreen struct {
	Text                 string
	CursorRow, CursorCol int
	Faint                [][]bool
}

func (a *agent) ComposerEmpty(screen ComposerScreen) bool {
	typing, ok := a.PromptType()
	if !ok {
		return false
	}
	rows := strings.Split(screen.Text, "\n")
	if screen.CursorRow < 0 || screen.CursorRow >= len(rows) {
		return false
	}
	row := rows[screen.CursorRow]
	if !strings.HasPrefix(row, typing.ComposerRowPrefix) || screen.CursorCol != uniseg.StringWidth(typing.ComposerRowPrefix) {
		return false
	}
	var faint []bool
	if screen.CursorRow < len(screen.Faint) {
		faint = screen.Faint[screen.CursorRow]
	}
	return restIsGhost(row[len(typing.ComposerRowPrefix):], screen.CursorCol, faint, typing.ComposerGhost == spec.GhostFaint)
}

func restIsGhost(rest string, col int, faint []bool, ghostFaint bool) bool {
	for g := uniseg.NewGraphemes(rest); g.Next(); col += g.Width() {
		if strings.TrimSpace(g.Str()) == "" {
			continue
		}
		if !ghostFaint || col >= len(faint) || !faint[col] {
			return false
		}
	}
	return true
}

func isKeyControl(r rune) bool { return r != '\n' && (r < 0x20 || (r >= 0x7f && r <= 0x9f)) }

const (
	pasteStart = "\x1b[200~"
	pasteEnd   = "\x1b[201~"
)

func (a *agent) PromptTypeWrite(text string) ([]byte, bool) {
	if !a.CanType(text) {
		return nil, false
	}
	typing, _ := a.PromptType()
	return []byte(pasteStart + text + pasteEnd + typing.Submit), true
}

func (a *agent) PromptIsCommand(text string) bool {
	typing, ok := a.PromptType()
	return ok && slices.ContainsFunc(typing.SkipPrefixes, func(prefix string) bool {
		return strings.HasPrefix(text, prefix)
	})
}

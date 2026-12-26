package composer

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"

	"github.com/rivo/uniseg"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

const ghostFaint = "faint"

func Empty(
	d *mapping.AliasDescriptor,
	screen terminal.ScreenState,
) bool {
	typing, declared := Typing(d)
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
	screen terminal.ScreenState,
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

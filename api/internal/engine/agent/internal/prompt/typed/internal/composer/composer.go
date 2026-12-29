package composer

import (
	"slices"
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
	return holdsNoWords(typing.Composer.Ghost, row[len(prefix):], screen.CursorRow, screen.CursorCol, screen)
}

func Free(
	d *mapping.AliasDescriptor,
	screen terminal.ScreenState,
) bool {
	takesPaste := screen.BracketedPaste && !screen.Unfinished
	drawn := !tellsWork(d) || footer(strings.Split(screen.Text, "\n"), screen.CursorRow) != ""
	if !takesPaste || !drawn {
		return false
	}
	return Empty(d, screen)
}

func Drafted(
	d *mapping.AliasDescriptor,
	screen terminal.ScreenState,
) bool {
	typing, declared := Typing(d)
	if !declared {
		return false
	}
	prefix, rows := typing.Composer.RowPrefix, strings.Split(screen.Text, "\n")
	width := uniseg.StringWidth(prefix)
	first, inside := inputLine(rows, screen.CursorRow, prefix, strings.Repeat(" ", width))
	if !inside {
		return false
	}
	for index := first; index <= screen.CursorRow; index++ {
		words := strings.TrimPrefix(rows[index], prefix)
		if index > first {
			words = strings.TrimPrefix(rows[index], strings.Repeat(" ", width))
		}
		if !holdsNoWords(typing.Composer.Ghost, words, index, width, screen) {
			return true
		}
	}
	return false
}

func Shown(
	d *mapping.AliasDescriptor,
	screen terminal.ScreenState,
) bool {
	typing, declared := Typing(d)
	if !declared {
		return false
	}
	return slices.ContainsFunc(strings.Split(screen.Text, "\n"), func(row string) bool {
		return strings.HasPrefix(row, typing.Composer.RowPrefix)
	})
}

func AtRest(
	d *mapping.AliasDescriptor,
	screen terminal.ScreenState,
) bool {
	if !tellsWork(d) {
		return true
	}
	if screen.Unfinished {
		return false
	}
	typing, _ := Typing(d)
	prefix, rows := typing.Composer.RowPrefix, strings.Split(screen.Text, "\n")
	_, inside := inputLine(rows, screen.CursorRow, prefix, strings.Repeat(" ", uniseg.StringWidth(prefix)))
	below := footer(rows, screen.CursorRow)
	complete := inside && below != ""
	return complete && !strings.Contains(below, unspaced(typing.Composer.AtWork))
}

func tellsWork(
	d *mapping.AliasDescriptor,
) bool {
	typing, declared := Typing(d)
	return declared && typing.Composer.AtWork != ""
}

func footer(
	rows []string,
	cursor int,
) string {
	below := min(max(cursor, 0)+1, len(rows))
	return unspaced(strings.Join(rows[below:], ""))
}

func unspaced(
	text string,
) string {
	return strings.Join(strings.Fields(text), "")
}

func inputLine(
	rows []string,
	cursor int,
	prefix string,
	indent string,
) (
	first int,
	inside bool,
) {
	if cursor >= len(rows) {
		return 0, false
	}
	for index := cursor; index >= 0; index-- {
		if strings.HasPrefix(rows[index], prefix) {
			return index, true
		}
		if strings.TrimSpace(rows[index]) != "" && !strings.HasPrefix(rows[index], indent) {
			return 0, false
		}
	}
	return 0, false
}

func holdsNoWords(
	ghost string,
	text string,
	row int,
	col int,
	screen terminal.ScreenState,
) bool {
	if ghost != ghostFaint {
		return strings.TrimSpace(text) == ""
	}
	var faint []bool
	if row < len(screen.Faint) {
		faint = screen.Faint[row]
	}
	for graphemes := uniseg.NewGraphemes(text); graphemes.Next(); col += graphemes.Width() {
		if strings.TrimSpace(graphemes.Str()) == "" {
			continue
		}
		if col >= len(faint) || !faint[col] {
			return false
		}
	}
	return true
}

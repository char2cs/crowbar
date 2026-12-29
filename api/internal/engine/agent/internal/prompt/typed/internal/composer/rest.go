package composer

import (
	"slices"
	"strings"

	"github.com/rivo/uniseg"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

const ellipsis = "…"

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
	first, inside := inputLine(rows, screen.CursorRow, prefix, strings.Repeat(" ", uniseg.StringWidth(prefix)))
	below := footer(rows, screen.CursorRow)
	complete := inside && unspaced(below) != ""
	signs := typing.Composer.AtWork
	return complete && !hinted(signs, below) && !active(signs, rows[:first])
}

func hinted(
	signs *mapping.AliasDescriptorAtWorkSpec,
	below string,
) bool {
	hint := unspaced(signs.Hint)
	if hint == "" {
		return false
	}
	if strings.Contains(unspaced(below), hint) {
		return true
	}
	below = strings.TrimSpace(below)
	last, cut := strings.CutSuffix(below[strings.LastIndex(below, "\n")+1:], ellipsis)
	if at := strings.LastIndex(last, signs.Separator); signs.Separator != "" && at >= 0 {
		last = last[at+len(signs.Separator):]
	}
	begun := unspaced(last)
	return cut && begun != "" && strings.HasPrefix(hint, begun)
}

func active(
	signs *mapping.AliasDescriptorAtWorkSpec,
	above []string,
) bool {
	aboveRule := above[:max(len(above)-1, 0)]
	for _, shown := range slices.Backward(aboveRule) {
		row := strings.TrimSpace(shown)
		if row == "" || !strings.HasPrefix(shown, row) {
			continue
		}
		return signs.Activity.Matches(row)
	}
	return false
}

func tellsWork(
	d *mapping.AliasDescriptor,
) bool {
	typing, declared := Typing(d)
	return declared && typing.Composer.AtWork != nil
}

func footer(
	rows []string,
	cursor int,
) string {
	below := min(max(cursor, 0)+1, len(rows))
	return strings.Join(rows[below:], "\n")
}

func unspaced(
	text string,
) string {
	return strings.Join(strings.Fields(text), "")
}

package terminal

import (
	"fmt"

	"github.com/rivo/uniseg"

	"github.com/char2cs/crowbar/api/tests/flows/fake/utter"
)

const (
	composerPrefix  = "❯\u00a0"
	EnableBracketed = "\x1b[?2004h"
	faintOn         = "\x1b[2m"
	faintOff        = "\x1b[0m"
	cursorBackFmt   = "\x1b[%dD"
	clearRow        = "\r\x1b[2K"
)

func composerRow(
	ghost string,
	draft utter.Draft,
) string {
	if draft.Text != "" {
		ghost = ""
	}
	row := clearRow + composerPrefix + draft.Text
	if ghost != "" {
		row += faintOn + ghost + faintOff
	}
	if back := composerBack(ghost, draft); back > 0 {
		row += fmt.Sprintf(cursorBackFmt, back)
	}
	return row
}

func composerBack(
	ghost string,
	draft utter.Draft,
) int {
	back := uniseg.StringWidth(ghost)
	if draft.CaretHome {
		back += uniseg.StringWidth(draft.Text)
	}
	return back
}

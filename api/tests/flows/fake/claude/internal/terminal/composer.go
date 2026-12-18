package terminal

import (
	"fmt"

	"github.com/rivo/uniseg"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"
)

const (
	composerPrefix  = "❯\u00a0"
	EnableBracketed = "\x1b[?2004h"
	faintOn         = "\x1b[2m"
	faintOff        = "\x1b[0m"
	cursorBackFmt   = "\x1b[%dD"
	clearRow        = "\r\x1b[2K"
)

func PaintComposer(
	screen *Screen,
	ghost string,
	draft utter.Draft,
) {
	if draft.Text != "" {
		ghost = ""
	}
	screen.Paint(clearRow + composerPrefix + draft.Text)
	if ghost != "" {
		screen.Paint(faintOn + ghost + faintOff)
	}
	back := composerBack(ghost, draft)
	if back > 0 {
		screen.Paint(fmt.Sprintf(cursorBackFmt, back))
	}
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

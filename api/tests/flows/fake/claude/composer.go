package main

import (
	"fmt"

	"github.com/rivo/uniseg"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

const (
	composerPrefix  = "❯\u00a0"
	enableBracketed = "\x1b[?2004h"
	faintOn         = "\x1b[2m"
	faintOff        = "\x1b[0m"
	cursorBackFmt   = "\x1b[%dD"
	clearRow        = "\r\x1b[2K"
)

func paintComposer(
	screen *Screen,
	composer script.Composer,
) {
	screen.Paint(clearRow + composerPrefix + composer.Draft)
	if composer.Ghost != "" {
		screen.Paint(faintOn + composer.Ghost + faintOff)
	}
	back := composerBack(composer)
	if back > 0 {
		screen.Paint(fmt.Sprintf(cursorBackFmt, back))
	}
}

func composerBack(
	composer script.Composer,
) int {
	back := uniseg.StringWidth(composer.Ghost)
	if composer.CaretHome {
		back += uniseg.StringWidth(composer.Draft)
	}
	return back
}

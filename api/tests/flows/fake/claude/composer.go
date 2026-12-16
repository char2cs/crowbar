package main

import (
	"fmt"

	"github.com/rivo/uniseg"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

const (
	composerPrefix  = "❯ "
	enableBracketed = "\x1b[?2004h"
	faintOn         = "\x1b[2m"
	faintOff        = "\x1b[0m"
	cursorBackFmt   = "\x1b[%dD"
)

func paintComposer(
	screen *Screen,
	composer script.Composer,
) {
	screen.Print(composerPrefix + composer.Draft)
	if composer.Ghost != "" {
		screen.Print(faintOn + composer.Ghost + faintOff)
	}
	back := composerBack(composer)
	if back > 0 {
		screen.Print(fmt.Sprintf(cursorBackFmt, back))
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

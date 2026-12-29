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
	clearRow        = "\r\x1b[2K"

	workingFooter = "esc to interrupt"
	restingFooter = "? for shortcuts"
	footerRule    = "────────"
	eraseFooter   = "\x1b[2B\r\x1b[2K\x1b[A\x1b[2K\x1b[A"
	backToLineFmt = "\x1b[2A\r\x1b[%dC"
	FooterRows    = "\r\n\r\n\x1b[2A"
)

func composerFrame(
	ghost string,
	draft utter.Draft,
	footer string,
) string {
	words, column := draft.Text, uniseg.StringWidth(composerPrefix)
	if !draft.CaretHome {
		column += uniseg.StringWidth(words)
	}
	if words == "" && ghost != "" {
		words = faintOn + ghost + faintOff
	}
	rows := clearRow + composerPrefix + words + "\r\n" + footerRule + "\r\n  " + footer
	return eraseFooter + rows + fmt.Sprintf(backToLineFmt, column)
}

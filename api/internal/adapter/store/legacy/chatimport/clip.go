package chatimport

import (
	"fmt"
	"unicode/utf8"
)

const (
	ValueBytes  = 80
	ReasonBytes = 320
)

func Clip(
	s string,
	n int,
) string {
	if len(s) <= n {
		return s
	}
	cut := n
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return fmt.Sprintf("%s…(%d bytes)", s[:cut], len(s))
}

const NoteBytes = 2048

package rust

import (
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"
)

const (
	rawMarker     = 'r'
	rawHash       = '#'
	escapedPrefix = 3
	quoteOverhead = 2
)

func Scan(src []byte) []int {
	state := &rustState{cursor: cursor.New(src)}
	for !state.cursor.Done() {
		state.token()
	}
	return state.lines
}

func (state *rustState) token() {
	current := state.cursor.Byte()
	switch {
	case state.cursor.HasPrefix("//"):
		state.lineComment()
	case state.cursor.HasPrefix(cursor.BlockOpen):
		state.block()
	case current == '"':
		state.cursor.SkipLiteral('"')
	case current == '\'':
		state.quote()
	case state.cursor.AtIdent():
		state.word()
	default:
		state.cursor.Step()
	}
}

func (state *rustState) lineComment() {
	if !state.safetyDirective() {
		state.lines = append(state.lines, state.cursor.Line())
	}
	state.cursor.SkipLine()
}

func (state *rustState) safetyDirective() bool {
	if !state.cursor.HasPrefix("// SAFETY:") {
		return false
	}
	for offset := -1; ; offset-- {
		switch state.cursor.Ahead(offset) {
		case ' ', '\t':
		case '\n', 0:
			return true
		default:
			return false
		}
	}
}

func (state *rustState) block() {
	state.lines = append(state.lines, state.cursor.Line())
	state.cursor.SkipNested(cursor.BlockOpen, cursor.BlockClose)
}

func (state *rustState) quote() {
	if state.cursor.Ahead(1) == cursor.Escape {
		state.cursor.Skip(escapedPrefix)
		state.cursor.SkipPast("'")
		return
	}
	width := state.cursor.RuneWidth(1)
	if state.cursor.Ahead(1+width) != '\'' {
		state.cursor.Step()
		return
	}
	state.cursor.Skip(width + quoteOverhead)
}

func (state *rustState) word() {
	if hashes, prefix, ok := state.rawStart(); ok {
		state.cursor.Skip(prefix)
		state.cursor.SkipPast("\"" + strings.Repeat("#", hashes))
		return
	}
	state.cursor.SkipIdent()
}

func (state *rustState) rawStart() (
	hashes int,
	prefix int,
	ok bool,
) {
	offset := 0
	if state.cursor.Byte() == 'b' || state.cursor.Byte() == 'c' {
		offset = 1
	}
	if state.cursor.Ahead(offset) != rawMarker {
		return 0, 0, false
	}
	offset++
	for state.cursor.Ahead(offset+hashes) == rawHash {
		hashes++
	}
	if state.cursor.Ahead(offset+hashes) != '"' {
		return 0, 0, false
	}
	return hashes, offset + hashes + 1, true
}

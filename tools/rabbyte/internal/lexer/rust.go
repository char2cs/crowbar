package lexer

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

func Rust(src []byte) []int {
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
		state.lines = append(state.lines, state.cursor.Line())
		state.cursor.SkipLine()
	case state.cursor.HasPrefix(blockOpen):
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

func (state *rustState) block() {
	state.lines = append(state.lines, state.cursor.Line())
	depth := 0
	for !state.cursor.Done() {
		depth += state.blockDelta()
		if depth == 0 {
			return
		}
	}
}

func (state *rustState) blockDelta() int {
	switch {
	case state.cursor.HasPrefix(blockOpen):
		state.cursor.Skip(len(blockOpen))
		return 1
	case state.cursor.HasPrefix(blockClose):
		state.cursor.Skip(len(blockClose))
		return -1
	}
	state.cursor.Step()
	return 0
}

func (state *rustState) quote() {
	if state.cursor.Ahead(1) == escape {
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

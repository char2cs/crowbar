package script

import (
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"
)

const (
	closingTag     = "</"
	lineComment    = "//"
	fragmentStart  = '>'
	extendsKeyword = "extends"
	blankBytes     = " \t\n"
)

func (state *scriptState) startsElement() bool {
	if !state.jsx || !state.regexAllowed() {
		return false
	}
	next := state.cursor.Ahead(1)
	startsTag := next == fragmentStart || next >= 'A' && next <= 'Z' || next >= 'a' && next <= 'z'
	return startsTag && !state.startsTypeParameters()
}

func (state *scriptState) startsTypeParameters() bool {
	offset := 1
	for isIdentByte(state.cursor.Ahead(offset)) {
		offset++
	}
	offset = state.skipBlanks(offset)
	if state.cursor.Ahead(offset) == ',' {
		return true
	}
	return state.hasConstraint(offset) && state.closesBeforeParen(offset)
}

func (state *scriptState) hasConstraint(offset int) bool {
	for index := range len(extendsKeyword) {
		if state.cursor.Ahead(offset+index) != extendsKeyword[index] {
			return false
		}
	}
	return !isIdentByte(state.cursor.Ahead(offset + len(extendsKeyword)))
}

func (state *scriptState) closesBeforeParen(offset int) bool {
	depth := 1
	for ; depth > 0 && state.cursor.Ahead(offset) != 0; offset++ {
		switch state.cursor.Ahead(offset) {
		case '<':
			depth++
		case '>':
			depth -= state.closingDelta(offset)
		}
	}
	return state.cursor.Ahead(state.skipBlanks(offset)) == '('
}

func (state *scriptState) closingDelta(offset int) int {
	if state.cursor.Ahead(offset-1) == '=' {
		return 0
	}
	return 1
}

func (state *scriptState) skipBlanks(offset int) int {
	for strings.IndexByte(blankBytes, state.cursor.Ahead(offset)) >= 0 {
		offset++
	}
	return offset
}

func isIdentByte(char byte) bool {
	return cursor.IsLetter(char) || char >= '0' && char <= '9' || char == '_' || char == '$'
}

func (state *scriptState) element() {
	state.cursor.Step()
	if !state.openingTag() {
		state.children()
	}
	state.value()
}

func (state *scriptState) openingTag() (selfClosing bool) {
	for !state.cursor.Done() {
		current := state.cursor.Byte()
		switch {
		case current == '>':
			selfClosing = state.cursor.Behind() == '/'
			state.cursor.Step()
			return selfClosing
		case current == '"' || current == '\'':
			state.cursor.Step()
			state.cursor.SkipPast(string(current))
		case current == '{':
			state.cursor.Step()
			state.embedded()
		case state.cursor.HasPrefix(lineComment) || state.cursor.HasPrefix(cursor.BlockOpen):
			state.token()
		default:
			state.cursor.Step()
		}
	}
	return false
}

func (state *scriptState) children() {
	for !state.cursor.Done() {
		switch {
		case state.cursor.HasPrefix(closingTag):
			state.cursor.SkipPast(">")
			return
		case state.cursor.Byte() == '<':
			state.element()
		case state.cursor.Byte() == '{':
			state.cursor.Step()
			state.embedded()
		default:
			state.cursor.Step()
		}
	}
}

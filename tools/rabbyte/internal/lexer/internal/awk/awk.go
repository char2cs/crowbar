package awk

import (
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"
)

const (
	awkRegexLeaders = "(,~!&|{};=<>+-*%^?:"
	awkValue        = 'a'
)

func Scan(src []byte) []int {
	state := &awkState{cursor: cursor.New(src), prevByte: '\n'}
	for !state.cursor.Done() {
		state.token()
	}
	return state.lines
}

func (state *awkState) token() {
	current := state.cursor.Byte()
	switch {
	case current == '#':
		state.comment()
	case current == '"':
		state.cursor.SkipString(current)
		state.prevByte = awkValue
	case current == '/' && state.regexAllowed():
		state.regex()
	case current == '\n':
		state.prevByte = current
		state.cursor.Step()
	case current == ' ' || current == '\t' || current == '\r':
		state.cursor.Step()
	case state.cursor.AtIdent():
		state.cursor.SkipIdent()
		state.prevByte = awkValue
	default:
		state.prevByte = current
		state.cursor.Step()
	}
}

func (state *awkState) comment() {
	if state.cursor.Pos() != 0 || !state.cursor.HasPrefix(cursor.ShebangMarker) {
		state.lines = append(state.lines, state.cursor.Line())
	}
	state.cursor.SkipLine()
}

func (state *awkState) regexAllowed() bool {
	return state.prevByte == '\n' || strings.IndexByte(awkRegexLeaders, state.prevByte) >= 0
}

func (state *awkState) regex() {
	state.cursor.Step()
	inClass := false
	for !state.cursor.Done() && state.cursor.Byte() != '\n' {
		current := state.cursor.Byte()
		state.cursor.Step()
		switch {
		case current == cursor.Escape:
			state.cursor.Step()
		case current == '[':
			inClass = true
		case current == ']':
			inClass = false
		case current == '/' && !inClass:
			state.prevByte = awkValue
			return
		}
	}
	state.prevByte = awkValue
}

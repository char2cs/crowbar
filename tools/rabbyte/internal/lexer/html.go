package lexer

import (
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"
)

const (
	htmlOpen     = "<!--"
	htmlClose    = "-->"
	scriptTag    = "script"
	styleTag     = "style"
	closerPrefix = "</"
)

func HTML(src []byte) []int {
	state := &htmlState{cursor: cursor.New(src)}
	for !state.cursor.Done() {
		state.token()
	}
	return state.lines
}

func (state *htmlState) expression() {
	state.cursor.Step()
	inner := &scriptState{cursor: state.cursor, jsx: true}
	inner.embedded()
	state.lines = append(state.lines, inner.lines...)
}

func (state *htmlState) token() {
	switch {
	case state.cursor.HasPrefix(htmlOpen):
		state.lines = append(state.lines, state.cursor.Line())
		state.cursor.SkipPast(htmlClose)
	case state.cursor.Byte() == '<' && isLetter(state.cursor.Ahead(1)):
		state.tag()
	case state.expressions && state.cursor.Byte() == '{':
		state.expression()
	default:
		state.cursor.Step()
	}
}

func isLetter(char byte) bool {
	return char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z'
}

func (state *htmlState) tag() {
	state.cursor.Step()
	start := state.cursor.Pos()
	state.cursor.SkipIdent()
	name := strings.ToLower(state.cursor.Slice(start))
	state.attributes()
	if name == scriptTag {
		state.embedded(name, Script)
	}
	if name == styleTag {
		state.embedded(name, CSS)
	}
}

func (state *htmlState) attributes() {
	for !state.cursor.Done() {
		current := state.cursor.Byte()
		if state.expressions && current == '{' {
			state.expression()
			continue
		}
		state.cursor.Step()
		switch current {
		case '>':
			return
		case '"', '\'':
			state.cursor.SkipPast(string(current))
		}
	}
}

func (state *htmlState) embedded(
	name string,
	scan Scanner,
) {
	closer := closerPrefix + name
	first := state.cursor.Line()
	start := state.cursor.Pos()
	for !state.cursor.Done() && !strings.EqualFold(state.upcoming(len(closer)), closer) {
		state.cursor.Step()
	}
	for _, line := range scan([]byte(state.cursor.Slice(start))) {
		state.lines = append(state.lines, first+line-1)
	}
}

func (state *htmlState) upcoming(length int) string {
	var upcoming strings.Builder
	for offset := range length {
		upcoming.WriteByte(state.cursor.Ahead(offset))
	}
	return upcoming.String()
}

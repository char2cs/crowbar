package lexer

import (
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"
)

const (
	regexLeaders      = "(,=:[!&|?{};+-*%>~^"
	expressionLeaders = "(,=:[!&|?+-*%>~^"
	valueMarker       = 'a'
	arrowMarker       = 1
	shebangMarker     = "#!"
)

func Script(src []byte) []int {
	return scanScript(&scriptState{cursor: cursor.New(src)})
}

func JSX(src []byte) []int {
	return scanScript(&scriptState{cursor: cursor.New(src), jsx: true})
}

func scanScript(state *scriptState) []int {
	for !state.cursor.Done() {
		state.token()
	}
	return state.lines
}

func (state *scriptState) embedded() {
	saved := state.braces
	state.braces = nil
	for !state.cursor.Done() {
		if state.cursor.Byte() == '}' && len(state.braces) == 0 {
			state.cursor.Step()
			break
		}
		state.token()
	}
	state.braces = saved
}

func (state *scriptState) token() {
	current := state.cursor.Byte()
	switch {
	case state.cursor.HasPrefix("//"):
		state.lines = append(state.lines, state.cursor.Line())
		state.cursor.SkipLine()
	case state.cursor.HasPrefix(blockOpen):
		state.lines = append(state.lines, state.cursor.Line())
		state.cursor.SkipPast(blockClose)
	case state.cursor.Pos() == 0 && state.cursor.HasPrefix(shebangMarker):
		state.cursor.SkipLine()
	case current == '"' || current == '\'':
		state.cursor.SkipString(current)
		state.value()
	case current == '`':
		state.template()
	case current == '<' && state.startsElement():
		state.element()
	case current == '/' && state.regexAllowed():
		state.regex()
	case state.cursor.AtIdent():
		state.word()
	case current == ' ' || current == '\t' || current == '\n' || current == '\r':
		state.cursor.Step()
	default:
		state.symbol(current)
	}
}

func (state *scriptState) value() {
	state.prevByte = valueMarker
	state.prevWord = ""
}

func (state *scriptState) symbol(current byte) {
	switch {
	case current == '{':
		state.braces = append(state.braces, state.expressionBrace())
	case current == '}':
		state.closeBrace()
		return
	case current == '>' && state.prevByte == '=':
		current = arrowMarker
	case isStep(current) && state.prevByte == current && state.cursor.Behind() == current:
		current = valueMarker
	}
	state.prevByte = current
	state.prevWord = ""
	state.cursor.Step()
}

func isStep(char byte) bool {
	return char == '+' || char == '-'
}

func (state *scriptState) closeBrace() {
	state.prevByte = '}'
	if len(state.braces) > 0 {
		last := len(state.braces) - 1
		if state.braces[last] {
			state.prevByte = valueMarker
		}
		state.braces = state.braces[:last]
	}
	state.prevWord = ""
	state.cursor.Step()
}

func (state *scriptState) expressionBrace() bool {
	if state.prevWord != "" {
		return isKeywordBeforeValue(state.prevWord) && state.prevWord != "else" && state.prevWord != "do"
	}
	return strings.IndexByte(expressionLeaders, state.prevByte) >= 0
}

func (state *scriptState) word() {
	start := state.cursor.Pos()
	state.cursor.SkipIdent()
	state.prevWord = state.cursor.Slice(start)
	state.prevByte = state.cursor.Behind()
}

func (state *scriptState) regexAllowed() bool {
	if state.prevByte == 0 {
		return true
	}
	if state.prevWord != "" {
		return isKeywordBeforeValue(state.prevWord)
	}
	return state.prevByte == arrowMarker || strings.IndexByte(regexLeaders, state.prevByte) >= 0
}

func isKeywordBeforeValue(word string) bool {
	switch word {
	case "return", "typeof", "case", "delete", "void", "throw", "in", "of", "instanceof", "new", "do", "else", "yield", "await":
		return true
	}
	return false
}

func (state *scriptState) regex() {
	state.cursor.Step()
	inClass := false
	for !state.cursor.Done() && state.cursor.Byte() != '\n' {
		current := state.cursor.Byte()
		state.cursor.Step()
		switch {
		case current == escape:
			state.cursor.Step()
		case current == '[':
			inClass = true
		case current == ']':
			inClass = false
		case current == '/' && !inClass:
			state.value()
			return
		}
	}
	state.value()
}

func (state *scriptState) template() {
	state.cursor.Step()
	for !state.cursor.Done() {
		switch {
		case state.cursor.Byte() == escape:
			state.cursor.Skip(2)
		case state.cursor.HasPrefix("${"):
			state.cursor.Skip(2)
			state.embedded()
		case state.cursor.Byte() == '`':
			state.cursor.Step()
			state.value()
			return
		default:
			state.cursor.Step()
		}
	}
}

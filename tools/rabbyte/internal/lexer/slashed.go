package lexer

import "github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"

const (
	blockOpen  = "/*"
	blockClose = "*/"
)

func Slashed(
	src []byte,
	lineMarker string,
) []int {
	state := &slashedState{cursor: cursor.New(src), lineMarker: lineMarker}
	for !state.cursor.Done() {
		state.token()
	}
	return state.lines
}

func (state *slashedState) token() {
	switch {
	case state.lineMarker != "" && state.cursor.HasPrefix(state.lineMarker):
		state.lines = append(state.lines, state.cursor.Line())
		state.cursor.SkipLine()
	case state.cursor.HasPrefix(blockOpen):
		state.lines = append(state.lines, state.cursor.Line())
		state.cursor.SkipPast(blockClose)
	case state.cursor.Byte() == '"' || state.cursor.Byte() == '\'':
		state.cursor.SkipString(state.cursor.Byte())
	default:
		state.cursor.Step()
	}
}

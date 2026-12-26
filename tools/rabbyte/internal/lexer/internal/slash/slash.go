package slash

import "github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"

const (
	doubleSlash = "//"
	noMarker    = ""
)

func Line(src []byte) []int {
	return scan(src, doubleSlash)
}

func Block(src []byte) []int {
	return scan(src, noMarker)
}

func scan(
	src []byte,
	lineMarker string,
) []int {
	state := &slashState{cursor: cursor.New(src), lineMarker: lineMarker}
	for !state.cursor.Done() {
		state.token()
	}
	return state.lines
}

func (state *slashState) token() {
	switch {
	case state.lineMarker != noMarker && state.cursor.HasPrefix(state.lineMarker):
		state.lines = append(state.lines, state.cursor.Line())
		state.cursor.SkipLine()
	case state.cursor.HasPrefix(cursor.BlockOpen):
		state.lines = append(state.lines, state.cursor.Line())
		state.cursor.SkipPast(cursor.BlockClose)
	case state.cursor.Byte() == '"' || state.cursor.Byte() == '\'':
		state.cursor.SkipString(state.cursor.Byte())
	default:
		state.cursor.Step()
	}
}

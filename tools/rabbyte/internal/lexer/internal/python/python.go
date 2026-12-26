package python

import (
	"github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"
)

const (
	tripleDouble = `"""`
	tripleSingle = `'''`
	tripleLength = 3
)

func Scan(src []byte) []int {
	state := &pythonState{cursor: cursor.New(src)}
	for !state.cursor.Done() {
		state.token()
	}
	return state.lines
}

func (state *pythonState) token() {
	current := state.cursor.Byte()
	switch {
	case current == '#':
		state.comment()
	case state.cursor.HasPrefix(tripleDouble):
		state.triple(tripleDouble)
	case state.cursor.HasPrefix(tripleSingle):
		state.triple(tripleSingle)
	case current == '"' || current == '\'':
		state.cursor.SkipString(current)
	default:
		state.cursor.Step()
	}
}

func (state *pythonState) comment() {
	if state.cursor.Pos() != 0 || !state.cursor.HasPrefix(cursor.ShebangMarker) {
		state.lines = append(state.lines, state.cursor.Line())
	}
	state.cursor.SkipLine()
}

func (state *pythonState) triple(delimiter string) {
	state.cursor.Skip(tripleLength)
	for !state.cursor.Done() {
		switch {
		case state.cursor.Byte() == cursor.Escape:
			state.cursor.Skip(cursor.EscapeWidth)
		case state.cursor.HasPrefix(delimiter):
			state.cursor.Skip(tripleLength)
			return
		default:
			state.cursor.Step()
		}
	}
}

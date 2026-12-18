package sql

import (
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"
)

const (
	sqlLineMarker = "--"
	dollarQuote   = "$$"
)

func Scan(src []byte) []int {
	state := &sqlState{cursor: cursor.New(src)}
	for !state.cursor.Done() {
		state.token()
	}
	return state.lines
}

func (state *sqlState) token() {
	current := state.cursor.Byte()
	switch {
	case state.cursor.HasPrefix(sqlLineMarker):
		state.lines = append(state.lines, state.cursor.Line())
		state.cursor.SkipLine()
	case state.cursor.HasPrefix(cursor.BlockOpen):
		state.lines = append(state.lines, state.cursor.Line())
		state.cursor.SkipPast(cursor.BlockClose)
	case state.cursor.HasPrefix(dollarQuote):
		state.cursor.Skip(len(dollarQuote))
		state.cursor.SkipPast(dollarQuote)
	case strings.IndexByte("'\"`", current) >= 0:
		state.quoted(current)
	default:
		state.cursor.Step()
	}
}

func (state *sqlState) quoted(quote byte) {
	state.cursor.Step()
	for !state.cursor.Done() {
		current := state.cursor.Byte()
		state.cursor.Step()
		if current != quote {
			continue
		}
		if state.cursor.Byte() != quote {
			return
		}
		state.cursor.Step()
	}
}

package lexer

import "github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"

type slashedState struct {
	cursor     *cursor.Cursor
	lines      []int
	lineMarker string
}

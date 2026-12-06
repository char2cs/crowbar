package lexer

import "github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"

type scriptState struct {
	cursor   *cursor.Cursor
	lines    []int
	braces   int
	prevByte byte
	prevWord string
}

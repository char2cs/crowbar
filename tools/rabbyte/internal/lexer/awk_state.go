package lexer

import "github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"

type awkState struct {
	cursor   *cursor.Cursor
	lines    []int
	prevByte byte
}

package script

import "github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"

type scriptState struct {
	cursor   *cursor.Cursor
	lines    []int
	braces   []bool
	jsx      bool
	prevByte byte
	prevWord string
}

package lexer

import "github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"

type shellState struct {
	cursor    *cursor.Cursor
	lines     []int
	delimiter string
	tabbed    bool
}

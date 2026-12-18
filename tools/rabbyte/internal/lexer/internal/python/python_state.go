package python

import "github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"

type pythonState struct {
	cursor *cursor.Cursor
	lines  []int
}

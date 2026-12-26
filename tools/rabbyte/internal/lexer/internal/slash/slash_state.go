package slash

import "github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"

type slashState struct {
	cursor     *cursor.Cursor
	lines      []int
	lineMarker string
}

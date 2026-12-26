package markup

import "github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"

type htmlState struct {
	cursor      *cursor.Cursor
	lines       []int
	expressions bool
}

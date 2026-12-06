package lexer

import "github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"

type swiftState struct {
	cursor *cursor.Cursor
	lines  []int
}

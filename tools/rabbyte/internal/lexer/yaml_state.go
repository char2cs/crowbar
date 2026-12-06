package lexer

import "github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"

type yamlState struct {
	cursor *cursor.Cursor
	lines  []int
}

package nogitrule

import "github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"

type dialect struct {
	skipBlock func(at *cursor.Cursor)
	skipQuote func(at *cursor.Cursor)
	resolve   func(name string, at *cursor.Cursor) string
}

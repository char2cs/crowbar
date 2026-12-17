package nogitrule

import (
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"
)

const (
	blockOpen   = "/*"
	blockClose  = "*/"
	lineOpen    = "//"
	rustSuffix  = ".rs"
	escapedChar = '\\'
	charWidth   = 3
	doubleQuote = '"'
	backtick    = '`'
	apostrophe  = '\''
	hash        = '#'
	rawPrefix   = "r"
)

func words(
	src []byte,
	path string,
) (found []word) {
	lex := &lexer{cursor: cursor.New(src), dialect: scriptDialect()}
	if strings.HasSuffix(path, rustSuffix) {
		lex.dialect = rustDialect()
	}
	for !lex.cursor.Done() {
		found = lex.next(found)
	}
	return found
}

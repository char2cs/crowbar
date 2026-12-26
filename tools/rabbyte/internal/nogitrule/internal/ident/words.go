package ident

import (
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"
)

const (
	blockOpen     = "/*"
	blockClose    = "*/"
	lineOpen      = "//"
	rustSuffix    = ".rs"
	escapedChar   = '\\'
	charWidth     = 3
	closingOffset = 2
	doubleQuote   = '"'
	backtick      = '`'
	apostrophe    = '\''
	hash          = '#'
	rawPrefix     = "r"
)

func Words(
	src []byte,
	path string,
) (found []Word) {
	lex := &lexer{cursor: cursor.New(src), dialect: scriptDialect()}
	if strings.HasSuffix(path, rustSuffix) {
		lex.dialect = rustDialect()
	}
	for !lex.cursor.Done() {
		found = lex.next(found)
	}
	return found
}

package nogitrule

import (
	"slices"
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

var rawStringPrefixes = []string{rawPrefix, "br", "cr"}

type dialect interface {
	skipBlock(at *cursor.Cursor)
	skipQuote(at *cursor.Cursor)
	resolve(name string, at *cursor.Cursor) string
}

type lexer struct {
	cursor  *cursor.Cursor
	dialect dialect
}

func words(
	src []byte,
	path string,
) (found []word) {
	lex := &lexer{cursor: cursor.New(src), dialect: scriptDialect{}}
	if strings.HasSuffix(path, rustSuffix) {
		lex.dialect = rustDialect{}
	}
	for !lex.cursor.Done() {
		found = lex.next(found)
	}
	return found
}

func (lex *lexer) next(found []word) []word {
	current := lex.cursor.Byte()
	switch {
	case lex.cursor.HasPrefix(lineOpen):
		lex.cursor.SkipLine()
	case lex.cursor.HasPrefix(blockOpen):
		lex.dialect.skipBlock(lex.cursor)
	case current == doubleQuote || current == backtick:
		lex.cursor.SkipLiteral(current)
	case current == apostrophe:
		lex.dialect.skipQuote(lex.cursor)
	case lex.cursor.AtIdent():
		return lex.identifier(found)
	default:
		lex.cursor.Step()
	}
	return found
}

func (lex *lexer) identifier(found []word) []word {
	line := lex.cursor.Line()
	start := lex.cursor.Pos()
	lex.cursor.SkipIdent()
	name := lex.dialect.resolve(lex.cursor.Slice(start), lex.cursor)
	if name == "" {
		return found
	}
	return append(found, word{name: name, line: line})
}

type scriptDialect struct{}

func (scriptDialect) skipBlock(at *cursor.Cursor) {
	at.SkipPast(blockClose)
}

func (scriptDialect) skipQuote(at *cursor.Cursor) {
	at.SkipString(apostrophe)
}

func (scriptDialect) resolve(
	name string,
	_ *cursor.Cursor,
) string {
	return name
}

type rustDialect struct{}

func (rustDialect) skipBlock(at *cursor.Cursor) {
	at.SkipNested(blockOpen, blockClose)
}

func (rustDialect) skipQuote(at *cursor.Cursor) {
	if at.Ahead(1) == escapedChar {
		at.Skip(charWidth)
		at.SkipPast(string(apostrophe))
		return
	}
	if at.Ahead(2) == apostrophe {
		at.Skip(charWidth)
		return
	}
	at.Step()
}

func (rustDialect) resolve(
	name string,
	at *cursor.Cursor,
) string {
	if !slices.Contains(rawStringPrefixes, name) {
		return name
	}
	hashes := 0
	for at.Ahead(hashes) == hash {
		hashes++
	}
	if at.Ahead(hashes) == doubleQuote {
		at.Skip(hashes + 1)
		at.SkipPast(string(doubleQuote) + strings.Repeat(string(hash), hashes))
		return ""
	}
	if name == rawPrefix && hashes == 1 {
		return rawIdentifier(at)
	}
	return name
}

func rawIdentifier(at *cursor.Cursor) string {
	at.Step()
	start := at.Pos()
	at.SkipIdent()
	return at.Slice(start)
}

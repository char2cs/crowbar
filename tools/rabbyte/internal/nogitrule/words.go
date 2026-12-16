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
)

func words(
	src []byte,
	path string,
) (found []word) {
	scan := &scan{cursor: cursor.New(src), rust: strings.HasSuffix(path, rustSuffix)}
	for !scan.cursor.Done() {
		found = scan.next(found)
	}
	return found
}

type scan struct {
	cursor *cursor.Cursor
	rust   bool
}

func (scan *scan) next(found []word) []word {
	current := scan.cursor.Byte()
	switch {
	case scan.cursor.HasPrefix(lineOpen):
		scan.cursor.SkipLine()
	case scan.cursor.HasPrefix(blockOpen) && scan.rust:
		scan.cursor.SkipNested(blockOpen, blockClose)
	case scan.cursor.HasPrefix(blockOpen):
		scan.cursor.SkipPast(blockClose)
	case current == '"' || current == '`':
		scan.cursor.SkipLiteral(current)
	case current == '\'':
		scan.quote()
	case scan.cursor.AtIdent():
		return scan.identifier(found)
	default:
		scan.cursor.Step()
	}
	return found
}

func (scan *scan) quote() {
	if !scan.rust {
		scan.cursor.SkipString('\'')
		return
	}
	if scan.cursor.Ahead(1) == escapedChar {
		scan.cursor.Skip(charWidth)
		scan.cursor.SkipPast("'")
		return
	}
	scan.cursor.Step()
}

func (scan *scan) identifier(found []word) []word {
	start := scan.cursor.Pos()
	line := scan.cursor.Line()
	scan.cursor.SkipIdent()
	name := scan.cursor.Slice(start)
	if scan.rust && isRawString(name, scan.cursor) {
		scan.rawString()
		return found
	}
	return append(found, word{name: name, line: line})
}

func isRawString(
	name string,
	at *cursor.Cursor,
) bool {
	prefixed := name == "r" || name == "br" || name == "cr"
	return prefixed && (at.Byte() == '"' || at.Byte() == '#')
}

func (scan *scan) rawString() {
	hashes := 0
	for scan.cursor.Byte() == '#' {
		hashes++
		scan.cursor.Step()
	}
	scan.cursor.Step()
	scan.cursor.SkipPast("\"" + strings.Repeat("#", hashes))
}

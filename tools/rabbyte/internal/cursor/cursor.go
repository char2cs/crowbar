package cursor

import (
	"bytes"
	"unicode"
	"unicode/utf8"
)

const (
	newline       = '\n'
	noByte        = 0
	Escape        = '\\'
	EscapeWidth   = 2
	BlockOpen     = "/*"
	BlockClose    = "*/"
	ShebangMarker = "#!"
)

type Cursor struct {
	src  []byte
	pos  int
	line int
}

func New(src []byte) *Cursor {
	return &Cursor{src: src, line: 1}
}

func (cursor *Cursor) Done() bool {
	return cursor.pos >= len(cursor.src)
}

func (cursor *Cursor) Line() int {
	return cursor.line
}

func (cursor *Cursor) Pos() int {
	return cursor.pos
}

func (cursor *Cursor) Byte() byte {
	return cursor.Ahead(0)
}

func (cursor *Cursor) Ahead(offset int) byte {
	index := cursor.pos + offset
	if index < 0 || index >= len(cursor.src) {
		return noByte
	}
	return cursor.src[index]
}

func (cursor *Cursor) Behind() byte {
	return cursor.Ahead(-1)
}

func (cursor *Cursor) RuneWidth(offset int) int {
	_, width := utf8.DecodeRune(cursor.src[min(cursor.pos+offset, len(cursor.src)):])
	return width
}

func (cursor *Cursor) HasPrefix(prefix string) bool {
	return bytes.HasPrefix(cursor.src[cursor.pos:], []byte(prefix))
}

func (cursor *Cursor) AtIdent() bool {
	current := cursor.Byte()
	letter := unicode.IsLetter(rune(current)) && current < utf8.RuneSelf
	digit := current >= '0' && current <= '9'
	return letter || digit || current == '_' || current == '$' || current >= utf8.RuneSelf
}

func (cursor *Cursor) Slice(from int) string {
	return string(cursor.src[from:cursor.pos])
}

func (cursor *Cursor) Step() {
	if cursor.Done() {
		return
	}
	if cursor.src[cursor.pos] == newline {
		cursor.line++
	}
	cursor.pos++
}

func (cursor *Cursor) Skip(count int) {
	for range count {
		cursor.Step()
	}
}

func (cursor *Cursor) SkipLine() {
	for !cursor.Done() && cursor.Byte() != newline {
		cursor.Step()
	}
}

func (cursor *Cursor) SkipPast(terminator string) {
	for !cursor.Done() && !cursor.HasPrefix(terminator) {
		cursor.Step()
	}
	cursor.Skip(len(terminator))
}

func (cursor *Cursor) SkipNested(
	opener string,
	closer string,
) {
	depth := 0
	for !cursor.Done() {
		depth += cursor.nestedDelta(opener, closer)
		if depth == 0 {
			return
		}
	}
}

func (cursor *Cursor) nestedDelta(
	opener string,
	closer string,
) int {
	switch {
	case cursor.HasPrefix(opener):
		cursor.Skip(len(opener))
		return 1
	case cursor.HasPrefix(closer):
		cursor.Skip(len(closer))
		return -1
	}
	cursor.Step()
	return 0
}

func (cursor *Cursor) SkipIdent() {
	for cursor.AtIdent() {
		cursor.Step()
	}
}

func (cursor *Cursor) SkipString(quote byte) {
	cursor.Step()
	for !cursor.Done() && cursor.Byte() != newline {
		if cursor.skipQuotedByte(quote) {
			return
		}
	}
}

func (cursor *Cursor) SkipLiteral(quote byte) {
	cursor.Step()
	for !cursor.Done() {
		if cursor.skipQuotedByte(quote) {
			return
		}
	}
}

func (cursor *Cursor) skipQuotedByte(quote byte) (closed bool) {
	current := cursor.Byte()
	cursor.Step()
	if current == Escape {
		cursor.Step()
		return false
	}
	return current == quote
}

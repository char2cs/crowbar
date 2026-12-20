package ident

import (
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"
)

func rustDialect() dialect {
	return dialect{
		skipBlock: skipRustBlock,
		skipQuote: skipRustQuote,
		resolve:   resolveRustName,
	}
}

func skipRustBlock(at *cursor.Cursor) {
	at.SkipNested(blockOpen, blockClose)
}

func skipRustQuote(at *cursor.Cursor) {
	if at.Ahead(1) == escapedChar {
		at.Skip(charWidth)
		at.SkipPast(string(apostrophe))
		return
	}
	if at.Ahead(closingOffset) == apostrophe {
		at.Skip(charWidth)
		return
	}
	at.Step()
}

func isRawPrefix(name string) bool {
	switch name {
	case rawPrefix, "br", "cr":
		return true
	}
	return false
}

func resolveRustName(
	name string,
	at *cursor.Cursor,
) string {
	if !isRawPrefix(name) {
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

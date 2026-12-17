package nogitrule

import "github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"

type lexer struct {
	cursor  *cursor.Cursor
	dialect dialect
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

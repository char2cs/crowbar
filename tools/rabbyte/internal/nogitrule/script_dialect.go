package nogitrule

import "github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"

func scriptDialect() dialect {
	return dialect{
		skipBlock: skipScriptBlock,
		skipQuote: skipScriptQuote,
		resolve:   resolveScriptName,
	}
}

func skipScriptBlock(at *cursor.Cursor) {
	at.SkipPast(blockClose)
}

func skipScriptQuote(at *cursor.Cursor) {
	at.SkipString(apostrophe)
}

func resolveScriptName(
	name string,
	_ *cursor.Cursor,
) string {
	return name
}

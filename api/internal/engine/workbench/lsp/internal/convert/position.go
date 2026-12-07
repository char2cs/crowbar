package convert

import "github.com/char2cs/crowbar/api/internal/domain/lsp"

func PositionFromLSP(
	line int,
	character int,
) lsp.Position {
	return lsp.Position{
		Line:      line,
		Character: character,
	}
}

func rangeFromLSP(
	raw LSPRange,
) lsp.Range {
	return lsp.Range{
		Start: PositionFromLSP(raw.Start.Line, raw.Start.Character),
		End:   PositionFromLSP(raw.End.Line, raw.End.Character),
	}
}

package convert

import (
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

func PositionFromLSP(
	line int,
	character int,
) span.Position {
	return span.Position{
		Line:      line,
		Character: character,
	}
}

func rangeFromLSP(
	raw LSPRange,
) span.Range {
	return span.Range{
		Start: PositionFromLSP(raw.Start.Line, raw.Start.Character),
		End:   PositionFromLSP(raw.End.Line, raw.End.Character),
	}
}

package inbound

import (
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/wire"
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
	raw wire.Range,
) span.Range {
	return span.Range{
		Start: PositionFromLSP(raw.Start.Line, raw.Start.Character),
		End:   PositionFromLSP(raw.End.Line, raw.End.Character),
	}
}

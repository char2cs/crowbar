package inbound

import (
	"github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/wire"
)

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
	raw wire.Range,
) lsp.Range {
	return lsp.Range{
		Start: PositionFromLSP(raw.Start.Line, raw.Start.Character),
		End:   PositionFromLSP(raw.End.Line, raw.End.Character),
	}
}

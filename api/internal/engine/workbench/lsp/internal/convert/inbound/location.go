package inbound

import (
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/fileuri"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/wire"
)

func LocationsFromLSP(
	raw []wire.Location,
) (out []span.Location) {
	if len(raw) == 0 {
		return nil
	}
	out = make([]span.Location, len(raw))
	for i, loc := range raw {
		out[i] = span.Location{
			FilePath: fileuri.PathFromURI(loc.URI),
			Range:    rangeFromLSP(loc.Range),
		}
	}
	return out
}

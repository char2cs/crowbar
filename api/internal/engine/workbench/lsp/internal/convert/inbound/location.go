package inbound

import (
	"github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/fileuri"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/wire"
)

func LocationsFromLSP(
	raw []wire.Location,
) (out []lsp.Location) {
	if len(raw) == 0 {
		return nil
	}
	out = make([]lsp.Location, len(raw))
	for i, loc := range raw {
		out[i] = lsp.Location{
			FilePath: fileuri.PathFromURI(loc.URI),
			Range:    rangeFromLSP(loc.Range),
		}
	}
	return out
}

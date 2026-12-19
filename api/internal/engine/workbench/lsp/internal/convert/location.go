package convert

import (
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

func LocationsFromLSP(
	raw []LSPLocation,
) (out []span.Location) {
	if len(raw) == 0 {
		return nil
	}
	out = make([]span.Location, len(raw))
	for i, loc := range raw {
		out[i] = span.Location{
			FilePath: PathFromURI(loc.URI),
			Range:    rangeFromLSP(loc.Range),
		}
	}
	return out
}

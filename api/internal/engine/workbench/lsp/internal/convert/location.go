package convert

import "github.com/char2cs/crowbar/api/internal/domain/lsp"

func LocationsFromLSP(
	raw []LSPLocation,
) (out []lsp.Location) {
	if len(raw) == 0 {
		return nil
	}
	out = make([]lsp.Location, len(raw))
	for i, loc := range raw {
		out[i] = lsp.Location{
			FilePath: PathFromURI(loc.URI),
			Range:    rangeFromLSP(loc.Range),
		}
	}
	return out
}

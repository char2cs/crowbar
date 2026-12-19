package inbound

import (
	"github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/fileuri"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/wire"
)

func WorkspaceEditFromLSP(
	raw wire.WorkspaceEdit,
) lsp.WorkspaceEdit {
	if len(raw.Changes) == 0 {
		return lsp.WorkspaceEdit{}
	}
	changes := make(map[string][]lsp.TextEdit, len(raw.Changes))
	for uri, edits := range raw.Changes {
		changes[fileuri.PathFromURI(uri)] = textEditsFromLSP(edits)
	}
	return lsp.WorkspaceEdit{Changes: changes}
}

func textEditsFromLSP(
	raw []wire.TextEdit,
) (out []lsp.TextEdit) {
	out = make([]lsp.TextEdit, len(raw))
	for i, edit := range raw {
		out[i] = lsp.TextEdit{
			Range:   rangeFromLSP(edit.Range),
			NewText: edit.NewText,
		}
	}
	return out
}

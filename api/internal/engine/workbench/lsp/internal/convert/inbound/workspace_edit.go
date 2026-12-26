package inbound

import (
	domainedit "github.com/char2cs/crowbar/api/internal/domain/lsp/edit"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/fileuri"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/wire"
)

func WorkspaceEditFromLSP(
	raw wire.WorkspaceEdit,
) domainedit.WorkspaceEdit {
	if len(raw.Changes) == 0 {
		return domainedit.WorkspaceEdit{}
	}
	changes := make(map[string][]domainedit.TextEdit, len(raw.Changes))
	for uri, edits := range raw.Changes {
		changes[fileuri.PathFromURI(uri)] = textEditsFromLSP(edits)
	}
	return domainedit.WorkspaceEdit{Changes: changes}
}

func textEditsFromLSP(
	raw []wire.TextEdit,
) (out []domainedit.TextEdit) {
	out = make([]domainedit.TextEdit, len(raw))
	for i, edit := range raw {
		out[i] = domainedit.TextEdit{
			Range:   rangeFromLSP(edit.Range),
			NewText: edit.NewText,
		}
	}
	return out
}

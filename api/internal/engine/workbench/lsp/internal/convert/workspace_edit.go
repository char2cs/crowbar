package convert

import "github.com/char2cs/crowbar/api/internal/domain/lsp"

func WorkspaceEditFromLSP(
	raw LSPWorkspaceEdit,
) lsp.WorkspaceEdit {
	if len(raw.Changes) == 0 {
		return lsp.WorkspaceEdit{}
	}
	changes := make(map[string][]lsp.TextEdit, len(raw.Changes))
	for uri, edits := range raw.Changes {
		changes[PathFromURI(uri)] = textEditsFromLSP(edits)
	}
	return lsp.WorkspaceEdit{Changes: changes}
}

func textEditsFromLSP(
	raw []LSPTextEdit,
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

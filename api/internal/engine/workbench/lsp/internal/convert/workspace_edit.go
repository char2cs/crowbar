package convert

import (
	"github.com/char2cs/crowbar/api/internal/domain/lsp/edit"
)

func WorkspaceEditFromLSP(
	raw LSPWorkspaceEdit,
) edit.WorkspaceEdit {
	if len(raw.Changes) == 0 {
		return edit.WorkspaceEdit{}
	}
	changes := make(map[string][]edit.TextEdit, len(raw.Changes))
	for uri, edits := range raw.Changes {
		changes[PathFromURI(uri)] = textEditsFromLSP(edits)
	}
	return edit.WorkspaceEdit{Changes: changes}
}

func textEditsFromLSP(
	raw []LSPTextEdit,
) (out []edit.TextEdit) {
	out = make([]edit.TextEdit, len(raw))
	for i, item := range raw {
		out[i] = edit.TextEdit{
			Range:   rangeFromLSP(item.Range),
			NewText: item.NewText,
		}
	}
	return out
}

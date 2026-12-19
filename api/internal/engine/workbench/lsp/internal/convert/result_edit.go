package convert

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/edit"
)

func WorkspaceEditFromResult(
	raw json.RawMessage,
) (
	result edit.WorkspaceEdit,
	err error,
) {
	if isNull(raw) {
		return edit.WorkspaceEdit{}, nil
	}
	var lspEdit LSPWorkspaceEdit
	if err := json.Unmarshal(raw, &lspEdit); err != nil {
		return edit.WorkspaceEdit{}, fmt.Errorf("convert: workspace lspEdit: %w", err)
	}
	return WorkspaceEditFromLSP(lspEdit), nil
}

func RelWorkspaceEdit(
	worktreePath string,
	raw json.RawMessage,
) json.RawMessage {
	var lspEdit map[string]json.RawMessage
	if err := json.Unmarshal(raw, &lspEdit); err != nil {
		return raw
	}
	if changes, ok := lspEdit["changes"]; ok {
		lspEdit["changes"] = relChanges(worktreePath, changes)
	}
	if docChanges, ok := lspEdit["documentChanges"]; ok {
		lspEdit["documentChanges"] = relDocumentChanges(worktreePath, docChanges)
	}
	return marshalOr(lspEdit, raw)
}

func relChanges(
	worktreePath string,
	raw json.RawMessage,
) json.RawMessage {
	var byURI map[string]json.RawMessage
	if err := json.Unmarshal(raw, &byURI); err != nil {
		return raw
	}
	byPath := make(map[string]json.RawMessage, len(byURI))
	for uri, edits := range byURI {
		byPath[WorkspaceRelPath(worktreePath, PathFromURI(uri))] = edits
	}
	return marshalOr(byPath, raw)
}

func relDocumentChanges(
	worktreePath string,
	raw json.RawMessage,
) json.RawMessage {
	var items []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return raw
	}
	for _, item := range items {
		relTextDocument(worktreePath, item)
	}
	return marshalOr(items, raw)
}

func relTextDocument(
	worktreePath string,
	item map[string]json.RawMessage,
) {
	var td map[string]json.RawMessage
	if err := json.Unmarshal(item["textDocument"], &td); err != nil {
		return
	}
	var uri string
	if err := json.Unmarshal(td["uri"], &uri); err != nil {
		return
	}
	rel, err := json.Marshal(WorkspaceRelPath(worktreePath, PathFromURI(uri)))
	if err != nil {
		return
	}
	td["uri"] = rel
	raw, err := json.Marshal(td)
	if err != nil {
		return
	}
	item["textDocument"] = raw
}

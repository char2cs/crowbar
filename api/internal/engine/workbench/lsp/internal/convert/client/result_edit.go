package client

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/fileuri"

	domainedit "github.com/char2cs/crowbar/api/internal/domain/lsp/edit"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/inbound"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/wire"
)

func WorkspaceEditFromResult(
	raw json.RawMessage,
) (
	result domainedit.WorkspaceEdit,
	err error,
) {
	if isNull(raw) {
		return domainedit.WorkspaceEdit{}, nil
	}
	var edit wire.WorkspaceEdit
	if err := json.Unmarshal(raw, &edit); err != nil {
		return domainedit.WorkspaceEdit{}, fmt.Errorf("convert: workspace edit: %w", err)
	}
	return inbound.WorkspaceEditFromLSP(edit), nil
}

func RelWorkspaceEdit(
	worktreePath string,
	raw json.RawMessage,
) json.RawMessage {
	var edit map[string]json.RawMessage
	if err := json.Unmarshal(raw, &edit); err != nil {
		return raw
	}
	if changes, ok := edit["changes"]; ok {
		edit["changes"] = relChanges(worktreePath, changes)
	}
	if docChanges, ok := edit["documentChanges"]; ok {
		edit["documentChanges"] = relDocumentChanges(worktreePath, docChanges)
	}
	return marshalOr(edit, raw)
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
		byPath[fileuri.WorkspaceRelPath(worktreePath, fileuri.PathFromURI(uri))] = edits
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
	rel, err := json.Marshal(fileuri.WorkspaceRelPath(worktreePath, fileuri.PathFromURI(uri)))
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

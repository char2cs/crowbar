package convert

import (
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/fileuri"
)

func TextDocumentPositionParams(
	path string,
	pos span.Position,
) map[string]any {
	return map[string]any{
		"textDocument": textDocument(path),
		"position":     position(pos),
	}
}

func ReferenceParams(
	path string,
	pos span.Position,
) map[string]any {
	return map[string]any{
		"textDocument": textDocument(path),
		"position":     position(pos),
		"context":      map[string]any{"includeDeclaration": true},
	}
}

func RenameParams(
	path string,
	pos span.Position,
	newName string,
) map[string]any {
	return map[string]any{
		"textDocument": textDocument(path),
		"position":     position(pos),
		"newName":      newName,
	}
}

func DocumentSymbolParams(
	path string,
) map[string]any {
	return map[string]any{
		"textDocument": textDocument(path),
	}
}

func textDocument(
	path string,
) map[string]any {
	return map[string]any{"uri": fileuri.URIFromPath(path)}
}

func position(
	pos span.Position,
) map[string]any {
	return map[string]any{
		"line":      pos.Line,
		"character": pos.Character,
	}
}

func rangeObject(
	rng span.Range,
) map[string]any {
	return map[string]any{
		"start": position(rng.Start),
		"end":   position(rng.End),
	}
}

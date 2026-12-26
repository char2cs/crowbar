package convert

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

func CodeActionParams(
	path string,
	rng span.Range,
	diagnostics json.RawMessage,
) map[string]any {
	var diags any = []any{}
	if len(diagnostics) > 0 && string(diagnostics) != "null" {
		diags = diagnostics
	}
	return map[string]any{
		"textDocument": textDocument(path),
		"range":        rangeObject(rng),
		"context":      map[string]any{"diagnostics": diags},
	}
}

func FormattingParams(
	path string,
	options lsp.FormattingOptions,
) map[string]any {
	return map[string]any{
		"textDocument": textDocument(path),
		"options": map[string]any{
			"tabSize":      options.TabSize,
			"insertSpaces": options.InsertSpaces,
		},
	}
}

func ExecuteCommandParams(
	command string,
	arguments json.RawMessage,
) (params map[string]any) {
	params = map[string]any{"command": command}
	if len(arguments) > 0 && string(arguments) != "null" {
		params["arguments"] = arguments
	}
	return params
}

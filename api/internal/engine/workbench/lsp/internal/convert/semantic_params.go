package convert

import "github.com/char2cs/crowbar/api/internal/domain/lsp/span"

func SemanticTokensDeltaParams(
	path string,
	previousResultID string,
) map[string]any {
	return map[string]any{
		"textDocument":     textDocument(path),
		"previousResultId": previousResultID,
	}
}

func SemanticTokensRangeParams(
	path string,
	rng span.Range,
) map[string]any {
	return map[string]any{
		"textDocument": textDocument(path),
		"range":        rangeObject(rng),
	}
}

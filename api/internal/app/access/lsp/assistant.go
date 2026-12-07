package lsp

import (
	"context"
	"encoding/json"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type Assistant interface {
	Completion(
		ctx context.Context,
		threadID string,
		filePath string,
		pos domlsp.Position,
	) (json.RawMessage, error)
	Hover(
		ctx context.Context,
		threadID string,
		filePath string,
		pos domlsp.Position,
	) (json.RawMessage, error)
	SignatureHelp(
		ctx context.Context,
		threadID string,
		filePath string,
		pos domlsp.Position,
	) (json.RawMessage, error)
}

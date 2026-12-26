package assistance

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

type Actions interface {
	CodeAction(
		ctx context.Context,
		threadID string,
		filePath string,
		rng span.Range,
		diagnostics json.RawMessage,
	) (json.RawMessage, error)
	CodeLens(
		ctx context.Context,
		threadID string,
		filePath string,
	) (json.RawMessage, error)
	CodeLensResolve(
		ctx context.Context,
		threadID string,
		filePath string,
		lens json.RawMessage,
	) (json.RawMessage, error)
}

func (a accessor) CodeAction(
	ctx context.Context,
	threadID string,
	filePath string,
	rng span.Range,
	diagnostics json.RawMessage,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := a.cwd(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.CodeAction(ctx, cwd, cwd, filePath, rng, diagnostics)
}

func (a accessor) CodeLens(
	ctx context.Context,
	threadID string,
	filePath string,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := a.cwd(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.CodeLens(ctx, cwd, cwd, filePath)
}

func (a accessor) CodeLensResolve(
	ctx context.Context,
	threadID string,
	filePath string,
	lens json.RawMessage,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := a.cwd(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.CodeLensResolve(ctx, cwd, cwd, filePath, lens)
}

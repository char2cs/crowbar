package assistance

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

type Assistant interface {
	Completion(
		ctx context.Context,
		threadID string,
		filePath string,
		pos span.Position,
	) (json.RawMessage, error)
	Hover(
		ctx context.Context,
		threadID string,
		filePath string,
		pos span.Position,
	) (json.RawMessage, error)
	SignatureHelp(
		ctx context.Context,
		threadID string,
		filePath string,
		pos span.Position,
	) (json.RawMessage, error)
}

func (a accessor) Completion(
	ctx context.Context,
	threadID string,
	filePath string,
	pos span.Position,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := a.cwd(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.Completion(ctx, cwd, cwd, filePath, pos)
}

func (a accessor) Hover(
	ctx context.Context,
	threadID string,
	filePath string,
	pos span.Position,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := a.cwd(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.Hover(ctx, cwd, cwd, filePath, pos)
}

func (a accessor) SignatureHelp(
	ctx context.Context,
	threadID string,
	filePath string,
	pos span.Position,
) (
	raw json.RawMessage,
	err error,
) {
	cwd, err := a.cwd(ctx, threadID)
	if err != nil {
		return nil, err
	}
	return a.engine.SignatureHelp(ctx, cwd, cwd, filePath, pos)
}

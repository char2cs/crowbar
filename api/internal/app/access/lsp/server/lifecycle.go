package server

import (
	"context"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type Lifecycle interface {
	Restart(
		ctx context.Context,
		threadID string,
		filePath string,
	) (domlsp.ServerStatus, error)
}

func (a accessor) Restart(
	ctx context.Context,
	threadID string,
	filePath string,
) (
	status domlsp.ServerStatus,
	err error,
) {
	cwd, err := a.cwd(ctx, threadID)
	if err != nil {
		return domlsp.ServerStatus{}, err
	}
	return a.engine.Restart(ctx, cwd, filePath)
}

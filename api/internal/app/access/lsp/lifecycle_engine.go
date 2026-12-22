package lsp

import (
	"context"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type lifecycleEngine interface {
	Restart(
		ctx context.Context,
		cwd string,
		filePath string,
	) (domlsp.ServerStatus, error)
	Release(
		ctx context.Context,
		cwd string,
	)
	Shutdown(
		ctx context.Context,
	)
}

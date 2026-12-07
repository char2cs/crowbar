package lsp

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

package lsp

import "context"

type Threads interface {
	Cwd(
		ctx context.Context,
		threadID string,
	) (string, error)
}

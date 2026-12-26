package lsp

import (
	"context"
	"fmt"
)

type cwd struct {
	threads Threads
}

func (c cwd) of(
	ctx context.Context,
	threadID string,
) (
	dir string,
	err error,
) {
	dir, err = c.threads.Cwd(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("access: lsp: thread cwd: %w", err)
	}
	return dir, nil
}

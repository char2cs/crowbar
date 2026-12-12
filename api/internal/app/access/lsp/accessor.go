package lsp

import (
	"context"
	"fmt"
)

func cwdOf(
	ctx context.Context,
	threads Threads,
	threadID string,
) (
	cwd string,
	err error,
) {
	cwd, err = threads.Cwd(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("access: lsp: thread cwd: %w", err)
	}
	return cwd, nil
}

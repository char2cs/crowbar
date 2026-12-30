package chatdir

import (
	"cmp"
	"context"
	"fmt"
)

type Directory interface {
	Directory(
		ctx context.Context,
		threadID string,
	) (
		string,
		error,
	)
}

func rooted(
	ctx context.Context,
	chats Directory,
	threadID string,
	placed string,
) (
	string,
	error,
) {
	own, err := chats.Directory(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("chat directory of %s: %w", threadID, err)
	}
	return cmp.Or(own, placed), nil
}

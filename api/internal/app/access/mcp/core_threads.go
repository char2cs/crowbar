package mcp

import (
	"context"
)

type CoreThreads interface {
	List(
		ctx context.Context,
		spaceID string,
	) (
		[]CoreThread,
		error,
	)
}

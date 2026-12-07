package server

import (
	"context"
	"io"
)

type spawnFunc func(
	ctx context.Context,
) (io.ReadWriteCloser, error)

package mount

import (
	"context"
	"runtime"
)

const imagePlatform = "darwin"

type Volume interface {
	Mount(ctx context.Context) error
	Unmount(ctx context.Context) error
}

func NewLimited(
	dir string,
	sizeBytes int64,
) (
	volume Volume,
) {
	if runtime.GOOS == imagePlatform {
		return NewImage(dir, sizeBytes, RunImage)
	}
	return NewTmpfs(dir, sizeBytes, RunMount, RunUnmount)
}

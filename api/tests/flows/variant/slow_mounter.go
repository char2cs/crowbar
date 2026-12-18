package variant

import (
	"context"
	"fmt"
	"os"

	"github.com/char2cs/crowbar/api/tests/flows/fault/slowfs"
)

const backingSuffix = ".backing"

type slowMounter struct {
	pause slowfs.Pause
}

func NewSlowMounter(
	pause slowfs.Pause,
) Mounter {
	return slowMounter{pause: pause}
}

func (m slowMounter) Mount(
	ctx context.Context,
	dir string,
) (
	release func(ctx context.Context) error,
	err error,
) {
	backing := dir + backingSuffix
	if err = os.MkdirAll(backing, fileDirMode); err != nil {
		return nil, fmt.Errorf("mount slow-fs volume: %w", err)
	}
	mounted, err := slowfs.NewSlowFS(backing, m.pause).Mount(ctx, dir)
	if err != nil {
		return nil, skipWhenUnavailable(fmt.Errorf("mount slow-fs volume: %w", err))
	}
	return func(context.Context) error { return mounted.Unmount() }, nil
}

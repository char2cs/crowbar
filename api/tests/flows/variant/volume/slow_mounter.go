package volume

import (
	"context"
	"fmt"
	"os"

	domainslow "github.com/char2cs/crowbar/api/tests/flows/fault/slow"
	"github.com/char2cs/crowbar/api/tests/flows/variant/bundled"
)

const BackingSuffix = ".backing"

type slowMounter struct {
	pause domainslow.Pause
}

func NewSlowMounter(
	pause domainslow.Pause,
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
	backing := dir + BackingSuffix
	if err = os.MkdirAll(backing, bundled.FileDirMode); err != nil {
		return nil, fmt.Errorf("mount slow-fs volume: %w", err)
	}
	mounted, err := domainslow.NewFS(backing, m.pause).Mount(ctx, dir)
	if err != nil {
		return nil, skipWhenUnavailable(fmt.Errorf("mount slow-fs volume: %w", err))
	}
	return func(context.Context) error { return mounted.Unmount() }, nil
}

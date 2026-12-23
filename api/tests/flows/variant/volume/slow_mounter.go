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
	arm func(),
	err error,
) {
	backing := dir + BackingSuffix
	if err = os.MkdirAll(backing, bundled.FileDirMode); err != nil {
		return nil, nil, fmt.Errorf("mount slow-fs volume: %w", err)
	}
	pause, arm := domainslow.Armed(m.pause)
	mounted, err := domainslow.NewFS(backing, pause).Mount(ctx, dir)
	if err != nil {
		return nil, nil, skipWhenUnavailable(fmt.Errorf("mount slow-fs volume: %w", err))
	}
	return func(context.Context) error { return mounted.Unmount() }, arm, nil
}

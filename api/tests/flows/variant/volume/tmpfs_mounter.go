package volume

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fault"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

type tmpfsMounter struct {
	size    int64
	mount   fault.CommandFunc
	unmount fault.CommandFunc
}

func NewTmpfsMounter(
	sizeBytes int64,
	mount fault.CommandFunc,
	unmount fault.CommandFunc,
) Mounter {
	return tmpfsMounter{size: sizeBytes, mount: mount, unmount: unmount}
}

func (m tmpfsMounter) Mount(
	ctx context.Context,
	dir string,
) (
	release func(ctx context.Context) error,
	err error,
) {
	volume := fault.NewTmpfs(dir, m.size, m.mount, m.unmount)
	if err = volume.Mount(ctx); err != nil {
		return nil, skipWhenUnavailable(fmt.Errorf("mount disk-full volume: %w", err))
	}
	return volume.Unmount, nil
}

func skipWhenUnavailable(
	err error,
) error {
	unavailable := errors.Is(err, fault.ErrMountDenied) || errors.Is(err, fault.ErrFuseUnavailable)
	if unavailable {
		return errors.Join(verdict.ErrSkipped, err)
	}
	return err
}

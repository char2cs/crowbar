package variant

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fault/mount"
	"github.com/char2cs/crowbar/api/tests/flows/fault/slowfs"
)

type tmpfsMounter struct {
	size    int64
	mount   mount.CommandFunc
	unmount mount.CommandFunc
}

func NewTmpfsMounter(
	sizeBytes int64,
	mount mount.CommandFunc,
	unmount mount.CommandFunc,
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
	volume := mount.NewTmpfs(dir, m.size, m.mount, m.unmount)
	if err = volume.Mount(ctx); err != nil {
		return nil, skipWhenUnavailable(fmt.Errorf("mount disk-full volume: %w", err))
	}
	return volume.Unmount, nil
}

func skipWhenUnavailable(
	err error,
) error {
	unavailable := errors.Is(err, mount.ErrMountDenied) || errors.Is(err, slowfs.ErrFuseUnavailable)
	if unavailable {
		return errors.Join(ErrSkipped, err)
	}
	return err
}

package volume

import (
	"context"
	"errors"
	"fmt"

	domainmount "github.com/char2cs/crowbar/api/tests/flows/fault/mount"
	"github.com/char2cs/crowbar/api/tests/flows/fault/slow"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

type tmpfsMounter struct {
	size    int64
	mount   domainmount.CommandFunc
	unmount domainmount.CommandFunc
}

func NewTmpfsMounter(
	sizeBytes int64,
	mount domainmount.CommandFunc,
	unmount domainmount.CommandFunc,
) Mounter {
	return tmpfsMounter{size: sizeBytes, mount: mount, unmount: unmount}
}

func (m tmpfsMounter) Mount(
	ctx context.Context,
	dir string,
) (
	release func(ctx context.Context) error,
	arm func(),
	err error,
) {
	volume := domainmount.NewTmpfs(dir, m.size, m.mount, m.unmount)
	if err = volume.Mount(ctx); err != nil {
		return nil, nil, skipWhenUnavailable(fmt.Errorf("mount disk-full volume: %w", err))
	}
	return volume.Unmount, func() {}, nil
}

func skipWhenUnavailable(
	err error,
) error {
	unavailable := errors.Is(err, domainmount.ErrMountDenied) || errors.Is(err, slow.ErrFuseUnavailable)
	if unavailable {
		return errors.Join(verdict.ErrSkipped, err)
	}
	return err
}

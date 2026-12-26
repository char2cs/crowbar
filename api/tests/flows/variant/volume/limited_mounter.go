package volume

import (
	"context"
	"errors"
	"fmt"

	domainmount "github.com/char2cs/crowbar/api/tests/flows/fault/mount"
	"github.com/char2cs/crowbar/api/tests/flows/fault/slow"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

type limitedMounter struct {
	size    int64
	limited func(dir string, sizeBytes int64) domainmount.Volume
}

func NewLimitedMounter(
	sizeBytes int64,
	limited func(dir string, sizeBytes int64) domainmount.Volume,
) Mounter {
	return limitedMounter{size: sizeBytes, limited: limited}
}

func (m limitedMounter) Mount(
	ctx context.Context,
	dir string,
) (
	release func(ctx context.Context) error,
	arm func(),
	err error,
) {
	volume := m.limited(dir, m.size)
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

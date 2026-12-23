package migration

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Upgrade interface {
	Run(
		ctx context.Context,
		offer registry.Offer,
		storage int,
	) error
}

type upgrade struct {
	registry registry.Registry
	enabled  func(id extension.ID) bool
	runner   Runner
}

func NewUpgrade(
	installed registry.Registry,
	enabled func(id extension.ID) bool,
	migrating Runner,
) Upgrade {
	return &upgrade{registry: installed, enabled: enabled, runner: migrating}
}

func (u *upgrade) Run(
	ctx context.Context,
	offer registry.Offer,
	storage int,
) error {
	held, err := u.registry.Records.Find(ctx, offer.ID)
	if err != nil {
		return err
	}
	if !held.Live() || storage <= held.StorageVersion {
		return nil
	}
	if u.enabled(offer.ID) {
		return u.runner.Run(ctx, offer.ID, held.StorageVersion, storage)
	}
	if err = u.raise(ctx, offer); err != nil {
		return err
	}
	if err = u.runner.Run(ctx, offer.ID, held.StorageVersion, storage); err != nil {
		return errors.Join(err, u.registry.Powering.Withdraw(ctx, offer.ID))
	}
	return nil
}

func (u *upgrade) raise(
	ctx context.Context,
	offer registry.Offer,
) error {
	if err := u.registry.Installing.Declare(ctx, offer); err != nil {
		return err
	}
	return u.registry.Powering.Enable(ctx, offer.ID)
}

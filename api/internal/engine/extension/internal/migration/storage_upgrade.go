package migration

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrator"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migratorport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/report"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	migrateFailure  = "extension: migrate %s: %w"
	inflightFailure = "extension: in-flight marker of %s: %w"
	closeFailure    = "extension: close after migrate of %s: %w"
)

type storageUpgrade struct {
	registry registry.Registry
	enabled  func(id extension.ID) bool
	open     func(ctx context.Context, id extension.ID) (instance.Opener, error)
	migrator func(exclusive migratorport.ExportMigratePool) migrator.Run
	inflight inflight.Inflight
	sleeper  clock.Sleeper
	reporter report.Sink
}

func NewUpgrade(
	installed registry.Registry,
	enabled func(id extension.ID) bool,
	open func(ctx context.Context, id extension.ID) (instance.Opener, error),
	migrating func(exclusive migratorport.ExportMigratePool) migrator.Run,
	marker inflight.Inflight,
	sleeper clock.Sleeper,
	reporter report.Sink,
) Upgrade {
	return &storageUpgrade{
		registry: installed,
		enabled:  enabled,
		open:     open,
		migrator: migrating,
		inflight: marker,
		sleeper:  sleeper,
		reporter: reporter,
	}
}

func (u *storageUpgrade) Run(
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
		return u.migrate(ctx, offer.ID, held.StorageVersion, storage)
	}
	if err = u.raise(ctx, offer); err != nil {
		return err
	}
	if err = u.migrate(ctx, offer.ID, held.StorageVersion, storage); err != nil {
		return errors.Join(err, u.registry.Powering.Withdraw(ctx, offer.ID))
	}
	return nil
}

func (u *storageUpgrade) raise(
	ctx context.Context,
	offer registry.Offer,
) error {
	if err := u.registry.Installing.Declare(ctx, offer); err != nil {
		return err
	}
	return u.registry.Powering.Enable(ctx, offer.ID)
}

func (u *storageUpgrade) migrate(
	ctx context.Context,
	id extension.ID,
	from int,
	to int,
) (
	err error,
) {
	if err = u.inflight.Enter(id); err != nil {
		return fmt.Errorf(inflightFailure, id, err)
	}
	defer func() {
		err = errors.Join(err, u.leave(id))
	}()
	opener, err := u.open(ctx, id)
	if err != nil {
		return err
	}
	instances := pool.New(opener, u.sleeper, u.reporter)
	defer func() {
		err = u.afterwards(ctx, id, err, instances.Lifecycle.Close(ctx))
	}()
	opened, err := opener.Open(ctx)
	if err != nil {
		return fmt.Errorf(migrateFailure, id, err)
	}
	defer func() {
		err = u.afterwards(ctx, id, err, opened.Close(ctx))
	}()
	_, err = u.migrator(NewPool(instances)).Migrate(ctx, migrator.ExportMigrateRequest{
		Extension: id,
		From:      storageFrom(from),
		To:        to,
		Instance:  opened,
	})
	if err != nil {
		return fmt.Errorf(migrateFailure, id, err)
	}
	return nil
}

func (u *storageUpgrade) afterwards(
	ctx context.Context,
	id extension.ID,
	migrated error,
	closing error,
) error {
	if migrated != nil || closing == nil {
		return errors.Join(migrated, closing)
	}
	u.reporter.Report(ctx, fmt.Errorf(closeFailure, id, closing))
	return nil
}

func (u *storageUpgrade) leave(
	id extension.ID,
) error {
	if err := u.inflight.Leave(id); err != nil {
		return fmt.Errorf(inflightFailure, id, err)
	}
	return nil
}

func storageFrom(
	version int,
) uint32 {
	if version < 0 || version > math.MaxUint32 {
		return 0
	}
	return uint32(version)
}

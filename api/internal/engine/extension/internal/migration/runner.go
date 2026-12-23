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
)

const (
	migrateFailure  = "extension: migrate %s: %w"
	inflightFailure = "extension: in-flight marker of %s: %w"
	closeFailure    = "extension: close after migrate of %s: %w"
)

type Runner interface {
	Run(
		ctx context.Context,
		id extension.ID,
		from int,
		to int,
	) error
}

type runner struct {
	open     func(ctx context.Context, id extension.ID) (instance.Opener, error)
	migrator func(exclusive migratorport.ExportMigratePool) migrator.Run
	inflight inflight.Inflight
	sleeper  clock.Sleeper
	reporter report.Sink
}

func NewRunner(
	open func(ctx context.Context, id extension.ID) (instance.Opener, error),
	migrating func(exclusive migratorport.ExportMigratePool) migrator.Run,
	marker inflight.Inflight,
	sleeper clock.Sleeper,
	reporter report.Sink,
) Runner {
	return &runner{open: open, migrator: migrating, inflight: marker, sleeper: sleeper, reporter: reporter}
}

func (r *runner) Run(
	ctx context.Context,
	id extension.ID,
	from int,
	to int,
) (
	err error,
) {
	if err = r.inflight.Enter(id); err != nil {
		return fmt.Errorf(inflightFailure, id, err)
	}
	defer func() {
		err = errors.Join(err, r.leave(id))
	}()
	opener, err := r.open(ctx, id)
	if err != nil {
		return err
	}
	instances := pool.New(opener, r.sleeper, r.reporter)
	defer func() {
		err = r.afterwards(ctx, id, err, instances.Lifecycle.Close(ctx))
	}()
	opened, err := opener.Open(ctx)
	if err != nil {
		return fmt.Errorf(migrateFailure, id, err)
	}
	defer func() {
		err = r.afterwards(ctx, id, err, opened.Close(ctx))
	}()
	_, err = r.migrator(NewPool(instances)).Migrate(ctx, migrator.ExportMigrateRequest{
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

func (r *runner) afterwards(
	ctx context.Context,
	id extension.ID,
	migrated error,
	closing error,
) error {
	if migrated != nil || closing == nil {
		return errors.Join(migrated, closing)
	}
	r.reporter.Report(ctx, fmt.Errorf(closeFailure, id, closing))
	return nil
}

func (r *runner) leave(
	id extension.ID,
) error {
	if err := r.inflight.Leave(id); err != nil {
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

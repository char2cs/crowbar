package extension

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrator"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migratorport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/migration"
)

const (
	crashTeardownFailure = "extension: teardown of crashed extension failed"
	installedFailure     = "extension: safe mode: list installed: %w"

	removeFailure = "extension: remove %s: %w"
	startWarning  = "extension: updated but not turned on"
)

func (e *engine) BeginRemoval(
	ctx context.Context,
	id domainextension.ID,
) error {
	if err := e.registry.Removing.BeginRemoval(ctx, id); err != nil {
		return fmt.Errorf(removeFailure, id, err)
	}
	return nil
}

func (e *engine) Remove(
	ctx context.Context,
	id domainextension.ID,
) error {
	if err := e.registry.Removing.Remove(ctx, id); err != nil {
		return fmt.Errorf(removeFailure, id, err)
	}
	return errors.Join(
		wrapRemoval(id, e.Drain(ctx, id)),
		wrapRemoval(id, e.statusLines.Clear(ctx, id)),
		wrapRemoval(id, e.unpacker.Removal.Remove(id)),
		wrapRemoval(id, e.registry.Approvals.Grants().Remove(ctx, id)),
		wrapRemoval(id, e.raised.Upkeep.ForgetOwner(ctx, id)),
	)
}

func (e *engine) exclusively(
	ctx context.Context,
	id domainextension.ID,
	run func() error,
) error {
	resume, err := e.hosts.Suspend(id)
	if err != nil {
		return err
	}
	defer func() {
		resume()
		e.redeliver(context.WithoutCancel(ctx), id)
	}()
	return run()
}

func (e *engine) startIfLive(
	ctx context.Context,
	id domainextension.ID,
) error {
	held, err := e.registry.Records.Find(ctx, id)
	if err != nil {
		return err
	}
	if !held.Live() || e.enabled(id) {
		return nil
	}
	if err = e.powerOn(ctx, id, e.registry.Powering.Withdraw); err == nil {
		err = e.register(id)
	}
	if err != nil {
		e.logger.WarnContext(ctx, startWarning, "extension", id, "error", err)
		e.registry.Records.Explain(id, err.Error())
	}
	return nil
}

func (e *engine) reactivate(
	id domainextension.ID,
) {
	if e.enabled(id) && !e.standing.Crashed(id) {
		e.activate(id)
		e.started(context.Background(), id)
	}
}

func (e *engine) migratorFor(
	exclusive migratorport.ExportMigratePool,
) migrator.Run {
	return e.contract.Migrator(exclusive, e.migrations, migration.NewSwap(e.unpacker, e.registry))
}

func (e *engine) Boot(
	ctx context.Context,
) (
	blamed []domainextension.ID,
	err error,
) {
	e.startup.Sweep(ctx)
	seeded := e.startup.SeedBundled(ctx)
	identified := e.registry.Accepting.IdentifyAll(ctx)
	blamed, err = e.safemode.Boot(ctx)
	if err == nil {
		e.keepBlame(blamed)
	}
	recovered := e.recovery.Recover(ctx, blamed)
	revived := e.bringUp(ctx, blamed, err)
	return blamed, errors.Join(seeded, identified, err, recovered, revived)
}

func (e *engine) bringUp(
	ctx context.Context,
	blamed []domainextension.ID,
	undecided error,
) error {
	if undecided != nil {
		return e.startup.Load(ctx)
	}
	return e.startup.Revive(ctx, blamed)
}

func (e *engine) goLive(
	ctx context.Context,
	id domainextension.ID,
) error {
	err := e.exclusively(ctx, id, func() error {
		return e.powerOn(ctx, id, e.registry.Powering.Withdraw)
	})
	if err != nil {
		return err
	}
	if err = e.register(id); err != nil {
		return err
	}
	e.started(ctx, id)
	return nil
}

func (e *engine) powerOn(
	ctx context.Context,
	id domainextension.ID,
	undo func(ctx context.Context, id domainextension.ID) error,
) error {
	if err := e.registry.Powering.Enable(ctx, id); err != nil {
		return err
	}
	name := e.standing.Name(id)
	if err := e.migrateCurrent(ctx, id); err != nil {
		return errors.Join(err, undo(ctx, id), e.teardown(ctx, id, name, e.Drain, e.withdraw))
	}
	return nil
}

func (e *engine) migrateCurrent(
	ctx context.Context,
	id domainextension.ID,
) error {
	held, err := e.registry.Records.Find(ctx, id)
	if err != nil {
		return err
	}
	offer, _, storage, err := e.offers.Of(currentPackage(held))
	if err != nil {
		return err
	}
	return e.upgrade.Run(ctx, offer, storage)
}

const drainFailure = "extension: drain %s: %w"

func (e *engine) Drain(
	ctx context.Context,
	id domainextension.ID,
) error {
	running, found := e.hosts.Take(id)
	e.broker.Runner.Drain(ctx, launch.StopScope{Owner: id})
	if !found {
		return nil
	}
	if err := running.Pool.Lifecycle.Close(ctx); err != nil {
		return fmt.Errorf(drainFailure, id, err)
	}
	return nil
}

func (e *engine) Shutdown(
	ctx context.Context,
) error {
	e.closed.Store(true)
	e.stop()
	<-e.stopped
	failures := []error{e.inflight.MarkClean()}
	for id, running := range e.hosts.TakeAll() {
		e.broker.Runner.Drain(ctx, launch.StopScope{Owner: id})
		failures = append(failures, running.Pool.Lifecycle.Close(ctx))
	}
	e.continuations.Closer.Shutdown()
	return errors.Join(failures...)
}

func (e *engine) crashObserver(
	ctx context.Context,
) (
	changed func(id domainextension.ID, state crash.State),
) {
	return func(
		id domainextension.ID,
		state crash.State,
	) {
		if state == crash.StateCrashed {
			e.tearDownCrashed(ctx, id)
		}
		e.announce(id)
	}
}

func (e *engine) announce(
	id domainextension.ID,
) {
	e.signals.Signal(event.Signal{Name: event.ExtensionChanged, Target: id.String()})
}

func (e *engine) tearDownCrashed(
	ctx context.Context,
	id domainextension.ID,
) {
	e.crashing.Lock()
	defer e.crashing.Unlock()
	if !e.standing.Crashed(id) {
		return
	}
	if err := e.teardown(ctx, id, e.standing.Name(id), e.stopProcesses, keepShown); err != nil {
		e.logger.ErrorContext(ctx, crashTeardownFailure, "extension", id, "error", err)
	}
}

func (e *engine) stopProcesses(
	ctx context.Context,
	id domainextension.ID,
) error {
	e.broker.Runner.Drain(ctx, launch.StopScope{Owner: id})
	return nil
}

func (e *engine) disableAll(
	ctx context.Context,
) error {
	ids, err := e.unpacker.Catalog.Installed()
	if err != nil {
		return fmt.Errorf(installedFailure, err)
	}
	var failures []error
	for _, id := range ids {
		failures = append(failures, e.Disable(ctx, id))
	}
	return errors.Join(failures...)
}

func (e *engine) ForgetSpace(
	ctx context.Context,
	spaceID string,
) error {
	return e.raised.Upkeep.ForgetSpace(ctx, spaceID)
}

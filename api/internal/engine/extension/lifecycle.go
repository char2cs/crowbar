package extension

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrator"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migratorport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/migration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/startup"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	installFailure = "extension: install: %w"
	removeFailure  = "extension: remove %s: %w"
	startWarning   = "extension: updated but not turned on"
)

func (e *engine) Install(
	ctx context.Context,
	path string,
) (
	installed *registry.Record,
	result domainextension.InstallResult,
	err error,
) {
	unpacked, err := e.unpacker.Stage(ctx, path)
	if err != nil {
		slog.WarnContext(ctx, "extension: package refused", "path", path, "err", err)
		return nil, "", fmt.Errorf(installFailure, err)
	}
	outcome, err := e.registry.Staging.Decide(ctx, candidateOf(unpacked))
	if err != nil {
		return nil, "", errors.Join(fmt.Errorf(installFailure, err), e.unpacker.Removal.Discard(unpacked.ID, unpacked.Version))
	}
	result, err = e.settleInstall(ctx, outcome, unpacked)
	if err != nil {
		return nil, "", fmt.Errorf(installFailure, err)
	}
	installed, err = e.registry.Records.Find(ctx, unpacked.ID)
	return installed, result, err
}

func (e *engine) settleInstall(
	ctx context.Context,
	outcome registry.Outcome,
	unpacked unpack.Result,
) (
	result domainextension.InstallResult,
	err error,
) {
	switch outcome {
	case registry.OutcomeInstall:
		return domainextension.Installed, e.first(ctx, unpacked)
	case registry.OutcomeUpdate:
		return e.update(ctx, unpacked)
	case registry.OutcomeAlreadyInstalled:
	}
	return domainextension.AlreadyInstalled, nil
}

func (e *engine) first(
	ctx context.Context,
	unpacked unpack.Result,
) error {
	offer, ask, _, err := e.offerOf(unpacked)
	if err != nil {
		return err
	}
	if err = e.unpacker.Rotation.Activate(unpacked.ID, unpacked.Version); err != nil {
		return err
	}
	if err = e.registry.Installing.Install(ctx, candidateOf(unpacked)); err != nil {
		return err
	}
	if err = e.registry.Approvals.Grants().Register(ctx, unpacked.ID, ask); err != nil {
		return err
	}
	if err = e.registry.Installing.Declare(ctx, offer); err != nil {
		return err
	}
	e.announce(unpacked.ID)
	return nil
}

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
	)
}

const (
	acceptFailure = "extension: accept update of %s: %w"
	noStagedFmt   = "staged update of %s"
)

func (e *engine) Accept(
	ctx context.Context,
	id domainextension.ID,
	decision registry.Decision,
) error {
	err := e.exclusively(id, func() error {
		return e.accept(ctx, id, decision)
	})
	if err != nil {
		return fmt.Errorf(acceptFailure, id, err)
	}
	e.reactivate(id)
	return nil
}

func (e *engine) accept(
	ctx context.Context,
	id domainextension.ID,
	decision registry.Decision,
) error {
	_, staged, err := e.staged(ctx, id)
	if err != nil {
		return err
	}
	_, ask, _, err := e.offerOf(staged)
	if err != nil {
		return err
	}
	if err = e.registry.Approvals.Grants().Accept(ctx, id, ask, decision); err != nil {
		return err
	}
	return e.apply(ctx, staged)
}

func (e *engine) exclusively(
	id domainextension.ID,
	run func() error,
) error {
	resume, err := e.hosts.Suspend(id)
	if err != nil {
		return err
	}
	defer resume()
	return run()
}

func (e *engine) staged(
	ctx context.Context,
	id domainextension.ID,
) (
	held *registry.Record,
	unpacked unpack.Result,
	err error,
) {
	held, err = e.registry.Records.Find(ctx, id)
	if err != nil {
		return nil, unpacked, err
	}
	if held == nil || held.Staged == nil {
		return nil, unpacked, fault.NotFound{What: fmt.Sprintf(noStagedFmt, id)}
	}
	return held, unpack.Result{ID: id, Version: held.Staged.Version.String(), Digest: held.Staged.Digest}, nil
}

func (e *engine) apply(
	ctx context.Context,
	staged unpack.Result,
) error {
	if err := e.Drain(ctx, staged.ID); err != nil {
		return err
	}
	if err := e.unpacker.Rotation.Activate(staged.ID, staged.Version); err != nil {
		return err
	}
	if err := e.finish(ctx, staged); err != nil {
		return err
	}
	if err := e.statusLines.Clear(ctx, staged.ID); err != nil {
		return err
	}
	return e.startIfLive(ctx, staged.ID)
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

func (e *engine) finish(
	ctx context.Context,
	staged unpack.Result,
) error {
	offer, _, storage, err := e.offerOf(staged)
	if err != nil {
		return err
	}
	held, err := e.registry.Records.Find(ctx, staged.ID)
	if err != nil {
		return err
	}
	if err = e.upgrade.Run(ctx, offer, storage); err != nil {
		return err
	}
	if err = startup.Retiring(e.logger, e.currentOffer, e.retire)(ctx, held, offer); err != nil {
		return err
	}
	if err = e.registry.Accepting.Accept(ctx, staged.ID); err != nil {
		return err
	}
	return errors.Join(e.unpacker.Rotation.Settle(staged.ID), e.redeclare(ctx, staged.ID, offer))
}

const retireFailure = "extension: retire settings of %s: %w"

func (e *engine) retire(
	ctx context.Context,
	held *registry.Record,
	next registry.Offer,
) error {
	offer, err := e.currentOffer(held)
	if err != nil {
		return fmt.Errorf(retireFailure, held.ID, err)
	}
	dropped, retyped := retired(offer.Entry.Contributions.Settings, next.Entry.Contributions.Settings)
	if err = e.retirer.Retire(ctx, held.ID, dropped, retyped); err != nil {
		return fmt.Errorf(retireFailure, held.ID, err)
	}
	return nil
}

func (e *engine) currentOffer(
	held *registry.Record,
) (
	offer registry.Offer,
	err error,
) {
	offer, _, _, err = e.offerOf(currentPackage(held))
	return offer, err
}

func retired(
	current []registry.Setting,
	next []registry.Setting,
) (
	dropped []setting.Key,
	retyped []setting.Key,
) {
	kinds := make(map[string]string, len(next))
	for _, declared := range next {
		kinds[declared.Key] = declared.Type
	}
	for _, declared := range current {
		kind, kept := kinds[declared.Key]
		if !kept {
			dropped = append(dropped, setting.Key(declared.Key))
			continue
		}
		if kind != declared.Type {
			retyped = append(retyped, setting.Key(declared.Key))
		}
	}
	return dropped, retyped
}

func (e *engine) redeclare(
	ctx context.Context,
	id domainextension.ID,
	offer registry.Offer,
) error {
	if err := e.registry.Installing.Redeclare(ctx, offer); err != nil {
		return err
	}
	e.announce(id)
	if !e.enabled(id) || e.crashed(id) {
		return nil
	}
	return e.register(id)
}

func (e *engine) update(
	ctx context.Context,
	unpacked unpack.Result,
) (
	result domainextension.InstallResult,
	err error,
) {
	err = e.exclusively(unpacked.ID, func() error {
		result, err = e.stageUpdate(ctx, unpacked)
		return err
	})
	if err == nil && result == domainextension.Updated {
		e.reactivate(unpacked.ID)
	}
	return result, err
}

func (e *engine) reactivate(
	id domainextension.ID,
) {
	if e.enabled(id) && !e.crashed(id) {
		e.activate(id)
	}
}

func (e *engine) stageUpdate(
	ctx context.Context,
	unpacked unpack.Result,
) (
	result domainextension.InstallResult,
	err error,
) {
	_, ask, _, err := e.offerOf(unpacked)
	if err != nil {
		return "", err
	}
	if err = e.registry.Staging.Stage(ctx, candidateOf(unpacked)); err != nil {
		return "", err
	}
	verdict, err := e.registry.Approvals.Grants().Update(ctx, unpacked.ID, ask)
	if err != nil {
		return "", err
	}
	if verdict == registry.VerdictReviewRequired {
		return domainextension.AwaitingReview, nil
	}
	return domainextension.Updated, e.apply(ctx, unpacked)
}

func (e *engine) offerOf(
	unpacked unpack.Result,
) (
	offer registry.Offer,
	ask registry.Ask,
	storage int,
	err error,
) {
	return registry.NewReader(e.unpacker.Catalog.Pinned(unpacked.Version)).Read(unpacked)
}

func (e *engine) recoverUpdates(
	ctx context.Context,
	blamed []domainextension.ID,
) error {
	ids, err := e.unpacker.Catalog.Installed()
	if err != nil {
		return err
	}
	failures := make([]error, 0, len(ids))
	for _, id := range ids {
		failures = append(failures, e.recoverUpdate(ctx, id, blamed))
	}
	return errors.Join(failures...)
}

func (e *engine) recoverUpdate(
	ctx context.Context,
	id domainextension.ID,
	blamed []domainextension.ID,
) error {
	held, err := e.registry.Records.Find(ctx, id)
	if err != nil {
		return err
	}
	if !hasStagedUpdate(held) {
		return nil
	}
	current, err := e.unpacker.Catalog.Current(id)
	if err != nil || current != held.Staged.Version.String() {
		return err
	}
	staged := unpack.Result{ID: id, Version: current, Digest: held.Staged.Digest}
	return e.exclusively(id, func() error {
		if !slices.Contains(blamed, id) {
			return e.finish(ctx, staged)
		}
		return e.finishBlamed(ctx, staged, held.StorageVersion)
	})
}

const rolledBack = "extension: update rolled back, its migration stopped the engine"

func (e *engine) finishBlamed(
	ctx context.Context,
	staged unpack.Result,
	stored int,
) error {
	_, _, storage, err := e.offerOf(staged)
	if err != nil {
		return err
	}
	if storage <= stored {
		return e.finish(ctx, staged)
	}
	e.logger.WarnContext(ctx, rolledBack, "extension", staged.ID, "version", staged.Version)
	_, err = migration.NewSwap(e.unpacker, e.registry).Restore(ctx, staged.ID)
	return err
}

func hasStagedUpdate(
	held *registry.Record,
) bool {
	return held != nil && held.Staged != nil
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
	recovered := e.recoverUpdates(ctx, blamed)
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
	err := e.exclusively(id, func() error {
		return e.powerOn(ctx, id, e.registry.Powering.Withdraw)
	})
	if err != nil {
		return err
	}
	return e.register(id)
}

func (e *engine) powerOn(
	ctx context.Context,
	id domainextension.ID,
	undo func(ctx context.Context, id domainextension.ID) error,
) error {
	if err := e.registry.Powering.Enable(ctx, id); err != nil {
		return err
	}
	name := e.displayName(id)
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
	offer, _, storage, err := e.offerOf(currentPackage(held))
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

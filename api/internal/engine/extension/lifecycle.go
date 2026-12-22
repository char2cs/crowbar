package extension

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrator"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/declaration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/incoming"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/migration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/seed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	installFailure = "extension: install: %w"
	removeFailure  = "extension: remove %s: %w"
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
		return nil, "", fmt.Errorf(installFailure, err)
	}
	outcome, err := e.registry.Staging.Decide(ctx, candidateOf(unpacked, 0))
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
	offer, ask, storage, err := e.offerOf(unpacked)
	if err != nil {
		return err
	}
	if err = e.unpacker.Rotation.Activate(unpacked.ID, unpacked.Version); err != nil {
		return err
	}
	if err = e.registry.Installing.Install(ctx, candidateOf(unpacked, storage)); err != nil {
		return err
	}
	if err = e.registry.Approvals.Grants().Register(ctx, unpacked.ID, ask); err != nil {
		return err
	}
	return e.registry.Installing.Declare(offer)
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
		wrapRemoval(id, e.statusLines.Replace(ctx, id, nil)),
		wrapRemoval(id, e.unpacker.Removal.Remove(id)),
		wrapRemoval(id, e.registry.Approvals.Grants().Remove(ctx, id)),
	)
}

func wrapRemoval(
	id domainextension.ID,
	err error,
) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf(removeFailure, id, err)
}

func candidateOf(
	unpacked unpack.Result,
	storage int,
) (
	offered registry.Candidate,
) {
	offered.ID = unpacked.ID
	offered.Release.Version = typed(offered.Release.Version, unpacked.Version)
	offered.Release.Digest = unpacked.Digest
	offered.Storage = storage
	return offered
}

func typed[T ~string](
	_ T,
	raw string,
) T {
	return T(raw)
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
	staged, err := e.staged(ctx, id)
	if err != nil {
		return fmt.Errorf(acceptFailure, id, err)
	}
	_, ask, _, err := e.offerOf(staged)
	if err != nil {
		return fmt.Errorf(acceptFailure, id, err)
	}
	if err = e.registry.Approvals.Grants().Accept(ctx, id, ask, decision); err != nil {
		return fmt.Errorf(acceptFailure, id, err)
	}
	if err = e.apply(ctx, staged); err != nil {
		return fmt.Errorf(acceptFailure, id, err)
	}
	return nil
}

func (e *engine) staged(
	ctx context.Context,
	id domainextension.ID,
) (
	unpacked unpack.Result,
	err error,
) {
	held, err := e.registry.Records.Find(ctx, id)
	if err != nil {
		return unpacked, err
	}
	if held == nil || held.Staged == nil {
		return unpacked, fault.NotFound{What: fmt.Sprintf(noStagedFmt, id)}
	}
	return unpack.Result{ID: id, Version: held.Staged.Version.String(), Digest: held.Staged.Digest}, nil
}

func (e *engine) apply(
	ctx context.Context,
	staged unpack.Result,
) error {
	resume, err := e.hosts.Suspend(staged.ID)
	if err != nil {
		return err
	}
	defer resume()
	if err = e.Drain(ctx, staged.ID); err != nil {
		return err
	}
	if err = e.unpacker.Rotation.Activate(staged.ID, staged.Version); err != nil {
		return err
	}
	return e.finish(ctx, staged)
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
	if storage > held.StorageVersion {
		if err = e.migrate(ctx, staged.ID, held.StorageVersion); err != nil {
			return err
		}
	}
	if err = e.retire(ctx, held, offer); err != nil {
		return err
	}
	if err = e.registry.Accepting.Accept(ctx, staged.ID, storage); err != nil {
		return err
	}
	return errors.Join(e.unpacker.Rotation.Settle(staged.ID), e.redeclare(staged.ID, offer))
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
	current := unpack.Result{ID: held.ID, Version: held.Current.Version.String(), Digest: held.Current.Digest}
	offer, _, _, err = e.offerOf(current)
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
	id domainextension.ID,
	offer registry.Offer,
) error {
	if err := e.registry.Installing.Redeclare(offer); err != nil {
		return err
	}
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
	_, ask, storage, err := e.offerOf(unpacked)
	if err != nil {
		return "", err
	}
	if err = e.registry.Staging.Stage(ctx, candidateOf(unpacked, storage)); err != nil {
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
	if !slices.Contains(blamed, id) {
		return e.finish(ctx, staged)
	}
	return e.finishBlamed(ctx, staged, held.StorageVersion)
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
	_, err = migration.NewSwap(e.unpacker, e.registry.Staging).Restore(ctx, staged.ID)
	return err
}

func hasStagedUpdate(
	held *registry.Record,
) bool {
	return held != nil && held.Staged != nil
}

const migrateFailure = "extension: migrate %s: %w"

func (e *engine) migrate(
	ctx context.Context,
	id domainextension.ID,
	from int,
) (
	err error,
) {
	if err = e.inflight.Enter(id); err != nil {
		return fmt.Errorf(inflightFailure, id, err)
	}
	defer func() {
		err = errors.Join(err, e.leave(id))
	}()
	opener, err := e.opener(ctx, id)
	if err != nil {
		return err
	}
	instance, err := opener.Open(ctx)
	if err != nil {
		return fmt.Errorf(migrateFailure, id, err)
	}
	instances := pool.New(opener, e.clock, e.reporter)
	defer func() {
		err = errors.Join(err, instance.Close(ctx), instances.Lifecycle.Close(ctx))
	}()
	migrating := e.contract.Migrator(
		migration.NewPool(instances),
		e.migrations,
		migration.NewSwap(e.unpacker, e.registry.Staging),
	)
	_, err = migrating.Migrate(ctx, migrator.ExportMigrateRequest{
		Extension: id,
		From:      storageFrom(from),
		Instance:  instance,
	})
	if err != nil {
		return fmt.Errorf(migrateFailure, id, err)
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

func (e *engine) Boot(
	ctx context.Context,
) (
	blamed []domainextension.ID,
	err error,
) {
	e.sweepLeftovers(ctx)
	seeded := e.seedBundled(ctx)
	identified := e.registry.Accepting.IdentifyAll(ctx)
	blamed, err = e.safemode.Boot(ctx)
	if err == nil {
		e.keepBlame(blamed)
	}
	recovered := e.recoverUpdates(ctx, blamed)
	return blamed, errors.Join(seeded, identified, recovered, err)
}

func (e *engine) sweepLeftovers(
	ctx context.Context,
) {
	swept := errors.Join(
		e.unpacker.Removal.Recover(),
		incoming.New(e.home, e.logger).Sweep(),
	)
	if swept != nil {
		e.logger.WarnContext(ctx, "extension: leftovers not removed", "error", swept)
	}
}

func (e *engine) seedBundled(
	ctx context.Context,
) error {
	installer := bundle.NewBundledUnpacker(e.home, declaration.Decoder(registry.Decode), e.wasm)
	enroller := registry.NewEnroll(e.registry, e.reader, e.clock.Now)
	err := seed.Seed(ctx, installer, enroller, e.bundled)
	if err == nil {
		return nil
	}
	e.logger.ErrorContext(ctx, "bundled git not installed", "error", err)
	marked := e.registry.Accepting.Fail(ctx, bundle.GitID, err.Error())
	return errors.Join(fmt.Errorf("boot: %w", err), marked)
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

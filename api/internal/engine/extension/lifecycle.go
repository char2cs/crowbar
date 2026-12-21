package extension

import (
	"context"
	"errors"
	"fmt"
	"math"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrator"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/declaration"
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

func (e *extension) Install(
	ctx context.Context,
	path string,
) (
	installed *registry.Record,
	err error,
) {
	unpacked, err := e.unpacker.Stage(ctx, path)
	if err != nil {
		return nil, fmt.Errorf(installFailure, err)
	}
	outcome, err := e.registry.Decide(ctx, candidateOf(unpacked, 0))
	if err != nil {
		return nil, errors.Join(fmt.Errorf(installFailure, err), e.unpacker.Removal.Discard(unpacked.ID, unpacked.Version))
	}
	switch outcome {
	case registry.OutcomeInstall:
		err = e.first(ctx, unpacked)
	case registry.OutcomeUpdate:
		err = e.update(ctx, unpacked)
	case registry.OutcomeAlreadyInstalled:
	}
	if err != nil {
		return nil, fmt.Errorf(installFailure, err)
	}
	return e.registry.Find(ctx, unpacked.ID)
}

func (e *extension) first(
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
	if err = e.registry.Install(ctx, candidateOf(unpacked, storage)); err != nil {
		return err
	}
	if err = e.registry.Grants().Register(ctx, unpacked.ID, ask); err != nil {
		return err
	}
	return e.registry.Declare(offer)
}

func (e *extension) BeginRemoval(
	ctx context.Context,
	id domainextension.ID,
) error {
	if err := e.registry.BeginRemoval(ctx, id); err != nil {
		return fmt.Errorf(removeFailure, id, err)
	}
	return nil
}

func (e *extension) Remove(
	ctx context.Context,
	id domainextension.ID,
) error {
	if err := e.registry.Remove(ctx, id); err != nil {
		return fmt.Errorf(removeFailure, id, err)
	}
	return errors.Join(
		wrapRemoval(id, e.Drain(ctx, id)),
		wrapRemoval(id, e.unpacker.Removal.Remove(id)),
		wrapRemoval(id, e.registry.Grants().Remove(ctx, id)),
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

func (e *extension) Accept(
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
	if err = e.registry.Grants().Accept(ctx, id, ask, decision); err != nil {
		return fmt.Errorf(acceptFailure, id, err)
	}
	if err = e.apply(ctx, staged); err != nil {
		return fmt.Errorf(acceptFailure, id, err)
	}
	return nil
}

func (e *extension) staged(
	ctx context.Context,
	id domainextension.ID,
) (
	unpacked unpack.Result,
	err error,
) {
	held, err := e.registry.Find(ctx, id)
	if err != nil {
		return unpacked, err
	}
	if held == nil || held.Staged == nil {
		return unpacked, fault.NotFound{What: fmt.Sprintf(noStagedFmt, id)}
	}
	return unpack.Result{ID: id, Version: held.Staged.Version.String(), Digest: held.Staged.Digest}, nil
}

func (e *extension) apply(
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

func (e *extension) finish(
	ctx context.Context,
	staged unpack.Result,
) error {
	offer, _, storage, err := e.offerOf(staged)
	if err != nil {
		return err
	}
	held, err := e.registry.Find(ctx, staged.ID)
	if err != nil {
		return err
	}
	if storage > held.StorageVersion {
		if err = e.migrate(ctx, staged.ID, held.StorageVersion); err != nil {
			return err
		}
	}
	if err = e.registry.Accept(ctx, staged.ID, storage); err != nil {
		return err
	}
	return errors.Join(e.unpacker.Rotation.Settle(staged.ID), e.redeclare(staged.ID, offer))
}

func (e *extension) redeclare(
	id domainextension.ID,
	offer registry.Offer,
) error {
	if err := e.registry.Redeclare(offer); err != nil {
		return err
	}
	if !e.enabled(id) {
		return nil
	}
	return e.register(id)
}

func (e *extension) update(
	ctx context.Context,
	unpacked unpack.Result,
) error {
	_, ask, storage, err := e.offerOf(unpacked)
	if err != nil {
		return err
	}
	if err = e.registry.Stage(ctx, candidateOf(unpacked, storage)); err != nil {
		return err
	}
	verdict, err := e.registry.Grants().Update(ctx, unpacked.ID, ask)
	if err != nil || verdict == registry.VerdictReviewRequired {
		return err
	}
	return e.apply(ctx, unpacked)
}

func (e *extension) offerOf(
	unpacked unpack.Result,
) (
	offer registry.Offer,
	ask registry.Ask,
	storage int,
	err error,
) {
	return registry.NewReader(e.unpacker.Catalog.Pinned(unpacked.Version)).Read(unpacked)
}

func (e *extension) recoverUpdates(
	ctx context.Context,
) error {
	ids, err := e.unpacker.Catalog.Installed()
	if err != nil {
		return err
	}
	failures := make([]error, 0, len(ids))
	for _, id := range ids {
		failures = append(failures, e.recoverUpdate(ctx, id))
	}
	return errors.Join(failures...)
}

func (e *extension) recoverUpdate(
	ctx context.Context,
	id domainextension.ID,
) error {
	held, err := e.registry.Find(ctx, id)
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
	return e.finish(ctx, unpack.Result{ID: id, Version: current, Digest: held.Staged.Digest})
}

func hasStagedUpdate(
	held *registry.Record,
) bool {
	return held != nil && held.Staged != nil
}

const migrateFailure = "extension: migrate %s: %w"

func (e *extension) migrate(
	ctx context.Context,
	id domainextension.ID,
	from int,
) (
	err error,
) {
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
	migrating := e.contract.Calling.Migrator(
		migration.Pool{Instances: instances},
		e.migrations,
		migration.Swap{Unpacker: e.unpacker, Registry: e.registry},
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

func (e *extension) Boot(
	ctx context.Context,
) (
	blamed []domainextension.ID,
	err error,
) {
	seeded := e.seedBundled(ctx)
	identified := e.registry.IdentifyAll(ctx)
	recovered := e.recoverUpdates(ctx)
	blamed, err = e.safemode.Boot(ctx)
	if err == nil {
		e.keepBlame(blamed)
	}
	return blamed, errors.Join(seeded, identified, recovered, err)
}

func (e *extension) seedBundled(
	ctx context.Context,
) error {
	installer := bundle.NewBundledUnpacker(e.home, declaration.Decoder(registry.Decode), e.wasm)
	enroller := registry.NewEnroll(e.registry, e.reader, e.clock.Now)
	err := seed.Seed(ctx, e.home, installer, enroller, e.bundled)
	if err == nil {
		return nil
	}
	e.logger.ErrorContext(ctx, "bundled git not installed", "error", err)
	marked := e.registry.Fail(ctx, bundle.GitID, err.Error())
	return errors.Join(fmt.Errorf("boot: %w", err), marked)
}

const drainFailure = "extension: drain %s: %w"

func (e *extension) Drain(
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

func (e *extension) Shutdown(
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

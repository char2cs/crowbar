package registry

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

const bundledClient = "engine"

type bundledEnroller struct {
	registry *holdings
	read     func(
		unpacked unpack.Result,
	) (
		Offer,
		Ask,
		int,
		error,
	)
	activate func(
		id extension.ID,
		version string,
	) error
	now    func() time.Time
	retire func(
		ctx context.Context,
		held *Record,
		next Offer,
	) error
}

func NewEnroll(
	registry Registry,
	read func(
		unpacked unpack.Result,
	) (
		Offer,
		Ask,
		int,
		error,
	),
	activate func(
		id extension.ID,
		version string,
	) error,
	now func() time.Time,
	retire func(
		ctx context.Context,
		held *Record,
		next Offer,
	) error,
) Enroller {
	return &bundledEnroller{registry: registry.held, read: read, activate: activate, now: now, retire: retire}
}

func (e *bundledEnroller) Enroll(
	ctx context.Context,
	unpacked unpack.Result,
	member bundle.Entry,
) error {
	offer, ask, storage, err := e.read(unpacked)
	if err != nil {
		return fmt.Errorf("enroll: read %s: %w", unpacked.ID, err)
	}
	installed, err := e.registry.records.Find(ctx, unpacked.ID)
	if err != nil {
		return err
	}
	update := enrolment{
		member:   member,
		offer:    offer,
		ask:      ask,
		storage:  storage,
		release:  record.Release{Version: record.Version(unpacked.Version), Digest: unpacked.Digest},
		decision: grant.Decision{Client: bundledClient, At: e.now()},
	}
	unknown := installed == nil || installed.Current.Version == ""
	foreign := !unknown && !member.OnAtStart && !installed.Bundled
	if unknown || foreign {
		return e.first(ctx, update)
	}
	if installed.Current == update.release {
		return e.keep(ctx, update)
	}
	return e.later(ctx, installed, update)
}

func (e *bundledEnroller) first(
	ctx context.Context,
	update enrolment,
) error {
	next := record.New(record.Candidate{ID: update.offer.ID, Release: update.release, Compat: record.CompatSupported})
	next.Bundled = true
	if err := e.askFirst(ctx, &next, update); err != nil {
		return err
	}
	if err := e.registry.records.Put(ctx, next); err != nil {
		return err
	}
	return e.activateRelease(update)
}

func (e *bundledEnroller) askFirst(
	ctx context.Context,
	next *record.Entry,
	update enrolment,
) error {
	if !update.member.OnAtStart {
		return e.registry.grants.Register(ctx, next.ID, update.ask)
	}
	if err := e.registry.grants.RegisterBundled(ctx, next.ID, update.ask, update.decision); err != nil {
		return err
	}
	return next.Enable()
}

func (e *bundledEnroller) keep(
	ctx context.Context,
	update enrolment,
) error {
	err := e.registry.records.Change(ctx, update.offer.ID, func(
		held *record.Entry,
	) error {
		held.Staged = nil
		return nil
	})
	if err != nil {
		return err
	}
	return e.activateRelease(update)
}

func (e *bundledEnroller) later(
	ctx context.Context,
	installed *Record,
	update enrolment,
) error {
	waits, err := e.updateAsk(ctx, update)
	if err != nil {
		return err
	}
	if waits {
		return e.hold(ctx, update)
	}
	newer := installed.Current.Version.Compare(update.release.Version) < 0
	migrated := installed.StorageVersion > 0
	behind := migrated && installed.StorageVersion < update.storage
	running := newer && installed.Live()
	if running && behind {
		return e.stage(ctx, update)
	}
	if newer && installed.StorageVersion <= update.storage {
		if err = e.retire(ctx, installed, update.offer); err != nil {
			return err
		}
	}
	return e.adopt(ctx, update)
}

func (e *bundledEnroller) updateAsk(
	ctx context.Context,
	update enrolment,
) (
	waits bool,
	err error,
) {
	if update.member.OnAtStart {
		return false, nil
	}
	verdict, err := e.registry.grants.Update(ctx, update.offer.ID, update.ask)
	return verdict == grant.ReviewRequired, err
}

func (e *bundledEnroller) approveAdded(
	ctx context.Context,
	update enrolment,
) error {
	if !update.member.OnAtStart {
		return nil
	}
	return e.registry.grants.Accept(ctx, update.offer.ID, update.ask, update.decision)
}

func (e *bundledEnroller) adopt(
	ctx context.Context,
	update enrolment,
) error {
	if err := e.approveAdded(ctx, update); err != nil {
		return err
	}
	err := e.registry.records.Change(ctx, update.offer.ID, func(
		held *record.Entry,
	) error {
		adopt(held, update.release)
		held.CheckStorage(update.storage)
		return nil
	})
	if err != nil {
		return err
	}
	return e.activateRelease(update)
}

func (e *bundledEnroller) stage(
	ctx context.Context,
	update enrolment,
) error {
	if err := e.approveAdded(ctx, update); err != nil {
		return err
	}
	if err := e.hold(ctx, update); err != nil {
		return err
	}
	return e.activateRelease(update)
}

func (e *bundledEnroller) hold(
	ctx context.Context,
	update enrolment,
) error {
	return e.registry.records.Change(ctx, update.offer.ID, func(
		held *record.Entry,
	) error {
		held.Staged = &update.release
		return nil
	})
}

func (e *bundledEnroller) activateRelease(
	update enrolment,
) error {
	return e.activate(update.offer.ID, update.release.Version.String())
}

func adopt(
	held *record.Entry,
	release record.Release,
) {
	if held.Current == release {
		return
	}
	previous := held.Current
	held.Previous = &previous
	held.Current = release
	held.Staged = nil
}

package registry

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

const bundledClient = "engine"

type bundledEnroller struct {
	registry *holdings
	reader   Reader
	now      func() time.Time
	retire   func(
		ctx context.Context,
		held *Record,
		next Offer,
	) error
}

func NewEnroll(
	registry Registry,
	reader Reader,
	now func() time.Time,
	retire func(
		ctx context.Context,
		held *Record,
		next Offer,
	) error,
) Enroller {
	return &bundledEnroller{registry: registry.held, reader: reader, now: now, retire: retire}
}

func (e *bundledEnroller) Enroll(
	ctx context.Context,
	unpacked unpack.Result,
) error {
	offer, ask, storage, err := e.reader.Read(unpacked)
	if err != nil {
		return fmt.Errorf("enroll: read %s: %w", unpacked.ID, err)
	}
	release := record.Release{Version: record.Version(unpacked.Version), Digest: unpacked.Digest}
	installed, err := e.registry.records.Find(ctx, unpacked.ID)
	if err != nil {
		return err
	}
	decision := grant.Decision{Client: bundledClient, At: e.now()}
	if installed == nil || installed.Current.Version == "" {
		return e.first(ctx, offer, ask, release, decision)
	}
	return e.later(ctx, installed, offer, ask, release, storage, decision)
}

func (e *bundledEnroller) first(
	ctx context.Context,
	offer Offer,
	ask grant.Ask,
	release record.Release,
	decision grant.Decision,
) error {
	if err := e.registry.grants.RegisterBundled(ctx, offer.ID, ask, decision); err != nil {
		return err
	}
	next := record.New(record.Candidate{ID: offer.ID, Release: release, Compat: record.CompatSupported})
	if err := next.Enable(); err != nil {
		return err
	}
	return e.registry.records.Put(ctx, next)
}

func (e *bundledEnroller) later(
	ctx context.Context,
	installed *Record,
	offer Offer,
	ask grant.Ask,
	release record.Release,
	storage int,
	decision grant.Decision,
) error {
	moved := installed.Current != release
	newer := installed.Current.Version.Compare(release.Version) < 0
	migrated := installed.StorageVersion > 0
	behind := migrated && installed.StorageVersion < storage
	running := newer && installed.Live()
	if running && behind {
		return e.stage(ctx, offer, ask, release, decision)
	}
	if newer && installed.StorageVersion <= storage {
		if err := e.retire(ctx, installed, offer); err != nil {
			return err
		}
	}
	if moved {
		if err := e.registry.grants.Accept(ctx, offer.ID, ask, decision); err != nil {
			return err
		}
	}
	return e.registry.records.Change(ctx, offer.ID, func(held *record.Entry) error {
		adopt(held, release)
		held.CheckStorage(storage)
		return nil
	})
}

func (e *bundledEnroller) stage(
	ctx context.Context,
	offer Offer,
	ask grant.Ask,
	release record.Release,
	decision grant.Decision,
) error {
	if err := e.registry.grants.Accept(ctx, offer.ID, ask, decision); err != nil {
		return err
	}
	return e.registry.records.Change(ctx, offer.ID, func(held *record.Entry) error {
		held.Staged = &release
		return nil
	})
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

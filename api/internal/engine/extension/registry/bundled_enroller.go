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
	reader   *Reader
	now      func() time.Time
}

func NewEnroll(
	registry Registry,
	reader *Reader,
	now func() time.Time,
) Enroller {
	return &bundledEnroller{registry: registry.held, reader: reader, now: now}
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
	installed, err := e.registry.records.Finding.Find(ctx, unpacked.ID)
	if err != nil {
		return err
	}
	if err = e.registry.Declare(offer); err != nil {
		return err
	}
	decision := grant.Decision{Client: bundledClient, At: e.now()}
	if installed == nil || installed.Current.Version == "" {
		return e.first(ctx, offer, ask, release, storage, decision)
	}
	return e.later(ctx, offer, ask, release, storage, decision)
}

func (e *bundledEnroller) first(
	ctx context.Context,
	offer Offer,
	ask grant.Ask,
	release record.Release,
	storage int,
	decision grant.Decision,
) error {
	if err := e.registry.grants.Registering.RegisterBundled(ctx, offer.ID, ask, decision); err != nil {
		return err
	}
	next := record.New(record.Candidate{ID: offer.ID, Release: release, Storage: storage, Compat: record.CompatSupported})
	if err := next.Enable(); err != nil {
		return err
	}
	if err := e.registry.records.Writing.Put(ctx, next); err != nil {
		return err
	}
	return e.registry.Enable(ctx, offer.ID)
}

func (e *bundledEnroller) later(
	ctx context.Context,
	offer Offer,
	ask grant.Ask,
	release record.Release,
	storage int,
	decision grant.Decision,
) error {
	var after record.Entry
	var moved bool
	err := e.registry.records.Writing.Change(ctx, offer.ID, func(held *record.Entry) error {
		moved = held.Current != release
		adopt(held, release)
		held.CheckStorage(storage)
		after = *held
		return nil
	})
	if err != nil {
		return err
	}
	if moved {
		if err = e.registry.grants.Updating.Accept(ctx, offer.ID, ask, decision); err != nil {
			return err
		}
	}
	if after.Desired != record.DesiredEnabled || after.State == record.StateNeedsNewerCrowbar {
		return nil
	}
	return e.registry.Enable(ctx, offer.ID)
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

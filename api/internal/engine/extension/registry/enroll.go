package registry

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

const bundledClient = "engine"

type Enroll struct {
	registry  *Registry
	approvals *grant.Approvals
	read      func(ctx context.Context, unpacked bundle.Unpacked) (Offer, grant.Ask, int, error)
	now       func() time.Time
}

func NewEnroll(
	registry *Registry,
	approvals *grant.Approvals,
	read func(ctx context.Context, unpacked bundle.Unpacked) (Offer, grant.Ask, int, error),
	now func() time.Time,
) *Enroll {
	return &Enroll{registry: registry, approvals: approvals, read: read, now: now}
}

func (e *Enroll) Enroll(
	ctx context.Context,
	unpacked bundle.Unpacked,
) error {
	offer, ask, storage, err := e.read(ctx, unpacked)
	if err != nil {
		return fmt.Errorf("enroll: read %s: %w", unpacked.ID, err)
	}
	release := record.Release{Version: record.Version(unpacked.Version), Digest: unpacked.Digest}
	installed, err := e.registry.records.Find(ctx, unpacked.ID)
	if err != nil {
		return err
	}
	if err = e.registry.Declare(offer); err != nil {
		return err
	}
	decision := grant.Decision{Client: bundledClient, At: e.now()}
	if installed == nil || installed.Current.Version == "" {
		return e.first(ctx, offer, ask, release, decision)
	}
	return e.later(ctx, offer, ask, release, storage, decision)
}

func (e *Enroll) first(
	ctx context.Context,
	offer Offer,
	ask grant.Ask,
	release record.Release,
	decision grant.Decision,
) error {
	if err := e.approvals.RegisterBundled(ctx, offer.ID, ask, decision); err != nil {
		return err
	}
	next := record.New(record.Candidate{ID: offer.ID, Release: release, Compat: record.CompatSupported})
	if err := next.Enable(); err != nil {
		return err
	}
	if err := e.registry.records.Put(ctx, next); err != nil {
		return err
	}
	return e.registry.Enable(ctx, offer.ID)
}

func (e *Enroll) later(
	ctx context.Context,
	offer Offer,
	ask grant.Ask,
	release record.Release,
	storage int,
	decision grant.Decision,
) error {
	var after record.Record
	var moved bool
	err := e.registry.records.Change(ctx, offer.ID, func(held *record.Record) error {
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
		if err = e.approvals.Accept(ctx, offer.ID, ask, decision); err != nil {
			return err
		}
	}
	if after.Desired != record.DesiredEnabled || after.State == record.StateNeedsNewerCrowbar {
		return nil
	}
	return e.registry.Enable(ctx, offer.ID)
}

func adopt(
	held *record.Record,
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

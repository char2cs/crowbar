package registry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

func (r *Registry) Decide(
	ctx context.Context,
	offered Candidate,
) (
	Outcome,
	error,
) {
	return r.records.Decide(ctx, offered)
}

func (r *Registry) Stage(
	ctx context.Context,
	offered Candidate,
) error {
	return r.records.Change(ctx, offered.ID, func(held *Record) error {
		return held.Stage(offered)
	})
}

func (r *Registry) Accept(
	ctx context.Context,
	id domain.ExtensionID,
	storageVersion int,
) error {
	return r.records.Change(ctx, id, func(held *Record) error {
		if err := held.Accept(); err != nil {
			return err
		}
		held.Migrated(storageVersion)
		return nil
	})
}

func (r *Registry) Unstage(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	return r.records.Change(ctx, id, func(held *Record) error {
		held.Staged = nil
		return nil
	})
}

func (r *Registry) Redeclare(
	offer Offer,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	if err := r.validate(offer); err != nil {
		return err
	}
	held, found := r.lookup(offer.ID)
	if !found || !held.available {
		r.putOff(offer)
		return nil
	}
	if err := r.requireFree(offer); err != nil {
		return err
	}
	definitions, err := tool.Build(offer.ID.String(), offer.Tools)
	if err != nil {
		return err
	}
	entry := offer.Entry
	entry.ID = offer.ID.String()
	if err = r.catalog.Enable(entry); err != nil {
		return err
	}
	r.tools.Set(offer.ID.String(), definitions)
	r.putOn(offer)
	return nil
}

func (r *Registry) putOff(
	offer Offer,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.declared[offer.ID] = declaration{offer: offer}
}

func (r *Registry) putOn(
	offer Offer,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.declared[offer.ID] = declaration{offer: offer, available: true}
}

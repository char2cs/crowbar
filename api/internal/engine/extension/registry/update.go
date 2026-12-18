package registry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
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

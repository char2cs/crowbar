package extension

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	acceptFailure = "extension: accept update of %s: %w"
	noStagedFmt   = "staged update of %s"
)

func (e *Extension) Accept(
	ctx context.Context,
	id domain.ExtensionID,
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

func (e *Extension) staged(
	ctx context.Context,
	id domain.ExtensionID,
) (
	unpacked bundle.Unpacked,
	err error,
) {
	held, err := e.registry.Find(ctx, id)
	if err != nil {
		return unpacked, err
	}
	if held == nil || held.Staged == nil {
		return unpacked, fault.NotFound{What: fmt.Sprintf(noStagedFmt, id)}
	}
	return bundle.Unpacked{ID: id, Version: held.Staged.Version.String(), Digest: held.Staged.Digest}, nil
}

func (e *Extension) apply(
	ctx context.Context,
	staged bundle.Unpacked,
) error {
	resume, err := e.hosts.suspend(staged.ID)
	if err != nil {
		return err
	}
	defer resume()
	if err = e.Drain(ctx, staged.ID); err != nil {
		return err
	}
	if err = e.unpacker.Activate(staged.ID, staged.Version); err != nil {
		return err
	}
	return e.finish(ctx, staged)
}

func (e *Extension) finish(
	ctx context.Context,
	staged bundle.Unpacked,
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
	return errors.Join(e.unpacker.Settle(staged.ID), e.redeclare(staged.ID, offer))
}

func (e *Extension) redeclare(
	id domain.ExtensionID,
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

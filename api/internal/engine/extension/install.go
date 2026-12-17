package extension

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	installFailure = "extension: install: %w"
	removeFailure  = "extension: remove %s: %w"
)

func (e *Extension) Install(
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
		return nil, errors.Join(fmt.Errorf(installFailure, err), e.unpacker.Discard(unpacked.ID, unpacked.Version))
	}
	switch outcome {
	case registry.OutcomeInstall:
		err = e.first(ctx, unpacked)
	case registry.OutcomeUpdate:
		err = e.update(ctx, unpacked)
	}
	if err != nil {
		return nil, fmt.Errorf(installFailure, err)
	}
	return e.registry.Find(ctx, unpacked.ID)
}

func (e *Extension) first(
	ctx context.Context,
	unpacked bundle.Unpacked,
) error {
	offer, ask, storage, err := e.offerOf(unpacked)
	if err != nil {
		return err
	}
	if err = e.unpacker.Activate(unpacked.ID, unpacked.Version); err != nil {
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

func (e *Extension) BeginRemoval(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	if err := e.registry.BeginRemoval(ctx, id); err != nil {
		return fmt.Errorf(removeFailure, id, err)
	}
	return nil
}

func (e *Extension) Remove(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	if err := e.registry.Remove(ctx, id); err != nil {
		return fmt.Errorf(removeFailure, id, err)
	}
	return errors.Join(
		wrapRemoval(id, e.Drain(ctx, id)),
		wrapRemoval(id, e.unpacker.Remove(id)),
		wrapRemoval(id, e.registry.Grants().Remove(ctx, id)),
	)
}

func wrapRemoval(
	id domain.ExtensionID,
	err error,
) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf(removeFailure, id, err)
}

func candidateOf(
	unpacked bundle.Unpacked,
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

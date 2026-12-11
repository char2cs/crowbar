package extension

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	installFailure = "extension: install: %w"
	removeFailure  = "extension: remove %s: %w"
	stillOn        = "Turn it off in Crowbar first"
)

func (e *Extension) Install(
	ctx context.Context,
	path string,
) (
	installed *registry.Record,
	err error,
) {
	unpacked, err := e.unpacker.Install(ctx, path)
	if err != nil {
		return nil, fmt.Errorf(installFailure, err)
	}
	offer, ask, _, err := e.reader.Read(unpacked)
	if err != nil {
		return nil, fmt.Errorf(installFailure, err)
	}
	if err = e.registry.Install(ctx, candidateOf(unpacked)); err != nil {
		return nil, fmt.Errorf(installFailure, err)
	}
	if err = e.registry.Grants().Register(ctx, unpacked.ID, ask); err != nil {
		return nil, fmt.Errorf(installFailure, err)
	}
	if err = e.registry.Declare(offer); err != nil {
		return nil, fmt.Errorf(installFailure, err)
	}
	return e.registry.Find(ctx, unpacked.ID)
}

func (e *Extension) Remove(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	if e.enabled(id) {
		return model.Refused{Reason: stillOn}
	}
	err := e.registry.Remove(ctx, id)
	return errors.Join(wrapRemoval(id, err), wrapRemoval(id, e.registry.Grants().Remove(ctx, id)))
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
) (
	offered registry.Candidate,
) {
	offered.ID = unpacked.ID
	offered.Release.Version = typed(offered.Release.Version, unpacked.Version)
	offered.Release.Digest = unpacked.Digest
	return offered
}

func typed[T ~string](
	_ T,
	raw string,
) T {
	return T(raw)
}

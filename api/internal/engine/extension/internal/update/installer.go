package update

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const installFailure = "extension: install: %w"

type installer struct {
	*applier
}

func (i *installer) Install(
	ctx context.Context,
	path string,
) (
	installed *registry.Record,
	result extension.InstallResult,
	err error,
) {
	unpacked, err := i.ports.Unpacker.Stage(ctx, path)
	if err != nil {
		slog.WarnContext(ctx, "extension: package refused", "path", path, "err", err)
		return nil, "", fmt.Errorf(installFailure, err)
	}
	outcome, err := i.ports.Registry.Staging.Decide(ctx, candidateOf(unpacked))
	if err != nil {
		return nil, "", errors.Join(fmt.Errorf(installFailure, err), i.ports.Unpacker.Removal.Discard(unpacked.ID, unpacked.Version))
	}
	result, err = i.settleInstall(ctx, outcome, unpacked)
	if err != nil {
		return nil, "", fmt.Errorf(installFailure, err)
	}
	installed, err = i.ports.Registry.Records.Find(ctx, unpacked.ID)
	return installed, result, err
}

func (i *installer) settleInstall(
	ctx context.Context,
	outcome registry.Outcome,
	unpacked unpack.Result,
) (
	result extension.InstallResult,
	err error,
) {
	switch outcome {
	case registry.OutcomeInstall:
		return extension.Installed, i.first(ctx, unpacked)
	case registry.OutcomeUpdate:
		return i.update(ctx, unpacked)
	case registry.OutcomeAlreadyInstalled:
	}
	return extension.AlreadyInstalled, nil
}

func (i *installer) update(
	ctx context.Context,
	unpacked unpack.Result,
) (
	result extension.InstallResult,
	err error,
) {
	err = i.ports.Exclusively(ctx, unpacked.ID, func() error {
		result, err = i.stage(ctx, unpacked)
		return err
	})
	if err == nil && result == extension.Updated {
		i.ports.Reactivate(unpacked.ID)
	}
	return result, err
}

func (i *installer) first(
	ctx context.Context,
	unpacked unpack.Result,
) error {
	offer, ask, _, err := i.ports.Offers.Of(unpacked)
	if err != nil {
		return err
	}
	if err = i.ports.Unpacker.Rotation.Activate(unpacked.ID, unpacked.Version); err != nil {
		return err
	}
	if err = i.ports.Registry.Installing.Install(ctx, candidateOf(unpacked)); err != nil {
		return err
	}
	if err = i.ports.Registry.Approvals.Grants().Register(ctx, unpacked.ID, ask); err != nil {
		return err
	}
	if err = i.ports.Registry.Installing.Declare(ctx, offer); err != nil {
		return err
	}
	i.ports.Announce(unpacked.ID)
	return nil
}

func candidateOf(
	unpacked unpack.Result,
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

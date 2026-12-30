package update

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/migration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/offer"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	rolledBack    = "extension: update rolled back, its migration stopped the engine"
	acceptFailure = "extension: accept update of %s: %w"
)

type applier struct {
	ports Ports
}

func (a *applier) Accept(
	ctx context.Context,
	id extension.ID,
	decision registry.Decision,
) error {
	err := a.ports.Exclusively(id, func() error {
		return a.accept(ctx, id, decision)
	})
	if err != nil {
		return fmt.Errorf(acceptFailure, id, err)
	}
	a.ports.Reactivate(id)
	return nil
}

func (a *applier) accept(
	ctx context.Context,
	id extension.ID,
	decision registry.Decision,
) error {
	_, staged, err := a.ports.Offers.Staged(ctx, id)
	if err != nil {
		return err
	}
	offered, ask, _, err := a.ports.Offers.Of(staged)
	if err != nil {
		return err
	}
	if err = requireReviewed(offered, ask, staged.Version, decision); err != nil {
		return err
	}
	if err = a.ports.Registry.Approvals.Grants().Accept(ctx, id, ask, decision); err != nil {
		return err
	}
	return a.apply(ctx, staged)
}

func (a *applier) stage(
	ctx context.Context,
	unpacked unpack.Result,
) (
	result extension.InstallResult,
	err error,
) {
	_, ask, _, err := a.ports.Offers.Of(unpacked)
	if err != nil {
		return "", err
	}
	if err = a.ports.Registry.Staging.Stage(ctx, candidateOf(unpacked)); err != nil {
		return "", err
	}
	verdict, err := a.ports.Registry.Approvals.Grants().Update(ctx, unpacked.ID, ask)
	if err != nil {
		return "", err
	}
	if verdict == registry.VerdictReviewRequired {
		return extension.AwaitingReview, nil
	}
	return extension.Updated, a.apply(ctx, unpacked)
}

func (a *applier) apply(
	ctx context.Context,
	staged unpack.Result,
) error {
	if err := a.ports.Drain(ctx, staged.ID); err != nil {
		return err
	}
	if err := a.ports.Unpacker.Rotation.Activate(staged.ID, staged.Version); err != nil {
		return err
	}
	if err := a.finish(ctx, staged); err != nil {
		return err
	}
	if err := a.ports.StatusLines.Clear(ctx, staged.ID); err != nil {
		return err
	}
	return a.ports.Start(ctx, staged.ID)
}

func (a *applier) finish(
	ctx context.Context,
	staged unpack.Result,
) error {
	offered, _, storage, err := a.ports.Offers.Of(staged)
	if err != nil {
		return err
	}
	held, err := a.ports.Registry.Records.Find(ctx, staged.ID)
	if err != nil {
		return err
	}
	if err = a.ports.Upgrade.Run(ctx, offered, storage); err != nil {
		return err
	}
	if err = a.ports.Retire(ctx, held, offered); err != nil {
		return err
	}
	if err = a.ports.Registry.Accepting.Accept(ctx, staged.ID); err != nil {
		return err
	}
	return errors.Join(a.ports.Unpacker.Rotation.Settle(staged.ID), a.redeclare(ctx, staged.ID, offered))
}

func (a *applier) redeclare(
	ctx context.Context,
	id extension.ID,
	offered registry.Offer,
) error {
	if err := a.ports.Registry.Installing.Redeclare(ctx, offered); err != nil {
		return err
	}
	return a.ports.Refresh(id)
}

func (a *applier) Recover(
	ctx context.Context,
	blamed []extension.ID,
) error {
	ids, err := a.ports.Unpacker.Catalog.Installed()
	if err != nil {
		return err
	}
	failures := make([]error, 0, len(ids))
	for _, id := range ids {
		failures = append(failures, a.recover(ctx, id, blamed))
	}
	return errors.Join(failures...)
}

func (a *applier) recover(
	ctx context.Context,
	id extension.ID,
	blamed []extension.ID,
) error {
	held, err := a.ports.Registry.Records.Find(ctx, id)
	if err != nil {
		return err
	}
	if !hasStagedUpdate(held) {
		return nil
	}
	current, err := a.ports.Unpacker.Catalog.Current(id)
	if err != nil || current != held.Staged.Version.String() {
		return err
	}
	staged := unpack.Result{ID: id, Version: current, Digest: held.Staged.Digest}
	return a.ports.Contain(ctx, held, a.ports.Exclusively(id, func() error {
		if !slices.Contains(blamed, id) {
			return a.finish(ctx, staged)
		}
		return a.finishBlamed(ctx, staged, held.StorageVersion)
	}))
}

func (a *applier) finishBlamed(
	ctx context.Context,
	staged unpack.Result,
	stored int,
) error {
	_, _, storage, err := a.ports.Offers.Of(staged)
	if err != nil {
		return err
	}
	if storage <= stored {
		return a.finish(ctx, staged)
	}
	a.ports.Logger.WarnContext(ctx, rolledBack, "extension", staged.ID, "version", staged.Version)
	_, err = migration.NewSwap(a.ports.Unpacker, a.ports.Registry).Restore(ctx, staged.ID)
	return err
}

func hasStagedUpdate(
	held *registry.Record,
) bool {
	return held != nil && held.Staged != nil && held.Staged.Version != held.Current.Version
}

func requireReviewed(
	offered registry.Offer,
	ask registry.Ask,
	version string,
	decision registry.Decision,
) error {
	if decision.Reviewed == "" {
		return nil
	}
	current, err := offer.Digest(offered, ask, version)
	if err != nil {
		return err
	}
	if decision.Reviewed != current {
		return offer.ErrReviewChanged
	}
	return nil
}

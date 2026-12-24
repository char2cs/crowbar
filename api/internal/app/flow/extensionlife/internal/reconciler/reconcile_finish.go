package reconciler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/entry"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	desiredUninstalling = "uninstalling"
	finishFailure       = "extensionlife: reconcile %s: %w"
)

func (r *reconciler) finish(
	ctx context.Context,
	held registry.Record,
) error {
	if held.Desired == desiredUninstalling {
		return wrapFinish(held, noted(ctx, r.uninstall.Uninstall(ctx, held.ID)))
	}
	if held.Desired == entry.DesiredDisabled && slices.Contains(liveStates(), string(held.State)) {
		return wrapFinish(held, r.power.Disable(ctx, held.ID))
	}
	return nil
}

func noted(
	ctx context.Context,
	err error,
) error {
	var remain notice.SecretsRemain
	if !errors.As(err, &remain) {
		return err
	}
	slog.WarnContext(ctx, "extensionlife: finished removal", "notice", remain.Error())
	return nil
}

func liveStates() []string {
	return []string{"idle", "running", "backoff", "crashed"}
}

func wrapFinish(
	held registry.Record,
	err error,
) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf(finishFailure, held.ID, err)
}

package reconciler

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/reconciler/port"
)

const reconcileFailure = "extensionlife: reconcile: %w"

type reconciler struct {
	sweep     port.ReconcileSweep
	drain     port.ReconcileDrain
	records   port.ReconcileRecords
	power     port.ReconcilePower
	uninstall port.ReconcileUninstall
}

func New(
	sweep port.ReconcileSweep,
	drain port.ReconcileDrain,
	records port.ReconcileRecords,
	power port.ReconcilePower,
	uninstall port.ReconcileUninstall,
) Syncer {
	return &reconciler{
		sweep:     sweep,
		drain:     drain,
		records:   records,
		power:     power,
		uninstall: uninstall,
	}
}

func (r *reconciler) Reconcile(
	ctx context.Context,
) error {
	failures := []error{r.sweep.Sweep(ctx), r.drain.Drain(ctx)}
	held, err := r.records.List(ctx)
	if err != nil {
		return errors.Join(append(failures, fmt.Errorf(reconcileFailure, err))...)
	}
	for _, record := range held {
		failures = append(failures, r.finish(ctx, record))
	}
	return errors.Join(failures...)
}

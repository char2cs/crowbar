package extensionlife

import (
	"context"
	"errors"
	"fmt"
)

const reconcileFailure = "extensionlife: reconcile: %w"

type Reconciler struct {
	sweep     ReconcileSweep
	drain     ReconcileDrain
	records   ReconcileRecords
	power     ReconcilePower
	uninstall ReconcileUninstall
}

func NewReconciler(
	sweep ReconcileSweep,
	drain ReconcileDrain,
	records ReconcileRecords,
	power ReconcilePower,
	uninstall ReconcileUninstall,
) *Reconciler {
	return &Reconciler{
		sweep:     sweep,
		drain:     drain,
		records:   records,
		power:     power,
		uninstall: uninstall,
	}
}

func (r *Reconciler) Reconcile(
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

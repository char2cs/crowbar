package reconcile

import (
	"context"
	"fmt"
)

const restartReason = "Crowbar restarted"

type BootLeases struct {
	orphans BootLeaseOrphans
	held    BootLeaseHeld
}

func NewBootLeases(
	orphans BootLeaseOrphans,
	held BootLeaseHeld,
) (
	l *BootLeases,
) {
	return &BootLeases{orphans: orphans, held: held}
}

func (l *BootLeases) Run(
	ctx context.Context,
) error {
	if err := l.orphans.Sweep(ctx); err != nil {
		return fmt.Errorf("reconcile: leases: sweep broker orphans: %w", err)
	}
	if err := l.held.LapseAllHeld(ctx, restartReason); err != nil {
		return fmt.Errorf("reconcile: leases: lapse held leases: %w", err)
	}
	return nil
}

package lease

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/scope"
)

type leasesPass struct {
	orphans BootLeaseOrphans
	held    BootLeaseHeld
}

func New(
	orphans BootLeaseOrphans,
	held BootLeaseHeld,
) BootLeases {
	return &leasesPass{orphans: orphans, held: held}
}

func (l *leasesPass) Run(
	ctx context.Context,
) error {
	if err := l.orphans.Sweep(ctx); err != nil {
		return fmt.Errorf("reconcile: leases: sweep broker orphans: %w", err)
	}
	if err := l.held.LapseAllOpen(ctx, scope.RestartReason); err != nil {
		return fmt.Errorf("reconcile: leases: lapse held leases: %w", err)
	}
	return nil
}

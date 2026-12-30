package bootstrap

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/lease"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/operation"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/placement"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/relocation"
)

type booter struct {
	leases     lease.BootLeases
	moves      relocation.BootMoves
	placements placement.BootPlacements
	operations operation.BootOperations
	stopped    func(ctx context.Context) error
	paths      func(ctx context.Context) error
	extensions func(ctx context.Context) error
	removals   func(ctx context.Context) error
	outbox     func(ctx context.Context) error
}

func New(
	leases lease.BootLeases,
	moves relocation.BootMoves,
	placements placement.BootPlacements,
	operations operation.BootOperations,
	stopped func(ctx context.Context) error,
	paths func(ctx context.Context) error,
	extensions func(ctx context.Context) error,
	removals func(ctx context.Context) error,
	outbox func(ctx context.Context) error,
) Boot {
	return &booter{
		leases:     leases,
		moves:      moves,
		placements: placements,
		operations: operations,
		stopped:    stopped,
		paths:      paths,
		extensions: extensions,
		removals:   removals,
		outbox:     outbox,
	}
}

func (b *booter) Run(
	ctx context.Context,
) error {
	return errors.Join(
		named("leases", b.leases.Run(ctx)),
		named("moves", b.moves.Run(ctx)),
		named("placements", b.placements.Run(ctx)),
		named("operations", b.operations.Run(ctx)),
		named("paths", b.paths(ctx)),
		named("extensions", b.extensions(ctx)),
		named("resume", b.operations.Resume(ctx)),
		named("removals", b.removals(ctx)),
		named("stopped", b.stopped(ctx)),
		named("relay", b.outbox(ctx)),
	)
}

func named(
	step string,
	err error,
) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("reconcile: boot: %s: %w", step, err)
}

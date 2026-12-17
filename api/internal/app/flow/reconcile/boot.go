package reconcile

import (
	"context"
	"errors"
	"fmt"
)

type Boot struct {
	leases     *BootLeases
	moves      *BootMoves
	placements *BootPlacements
	operations *BootOperations
	extensions func(ctx context.Context) error
	outbox     func(ctx context.Context) error
}

func NewBoot(
	leases *BootLeases,
	moves *BootMoves,
	placements *BootPlacements,
	operations *BootOperations,
	extensions func(ctx context.Context) error,
	outbox func(ctx context.Context) error,
) (
	b *Boot,
) {
	return &Boot{
		leases:     leases,
		moves:      moves,
		placements: placements,
		operations: operations,
		extensions: extensions,
		outbox:     outbox,
	}
}

func (b *Boot) Run(
	ctx context.Context,
) error {
	return errors.Join(
		named("leases", b.leases.Run(ctx)),
		named("moves", b.moves.Run(ctx)),
		named("placements", b.placements.Run(ctx)),
		named("operations", b.operations.Run(ctx)),
		named("extensions", b.extensions(ctx)),
		named("resume", b.operations.Resume(ctx)),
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

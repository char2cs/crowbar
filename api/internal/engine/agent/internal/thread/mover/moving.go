package mover

import (
	"context"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	placementport "github.com/char2cs/crowbar/api/internal/engine/agent/port/placement"
)

type moving struct {
	ledger    ledgerport.Ledger
	placement placementport.Placer
	folders   interface {
		FolderOf(
			ctx context.Context,
			thread domainthread.ID,
		) (
			string,
			error,
		)
	}
	records   Records
	spaceRoot func(ctx context.Context, spaceID string) (string, error)
}

func New(
	ledger ledgerport.Ledger,
	placement placementport.Placer,
	folders interface {
		FolderOf(
			ctx context.Context,
			thread domainthread.ID,
		) (
			string,
			error,
		)
	},
	records Records,
	spaceRoot func(ctx context.Context, spaceID string) (string, error),
) Mover {
	return &moving{ledger: ledger, placement: placement, folders: folders, records: records, spaceRoot: spaceRoot}
}

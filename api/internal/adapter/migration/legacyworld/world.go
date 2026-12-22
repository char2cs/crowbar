package legacyworld

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placements"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/source"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	"github.com/char2cs/crowbar/api/internal/core/home"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type World struct {
	*source.FolderChats
	*source.Drop
	snapshot snapshot.Snapshot
	records  workspace.Records
	trees    placements.Tree
	ledgers  map[string][]ledgerrow.Row
	closers  []func() error
}

func (w World) Snapshot(
	context.Context,
	home.Home,
) (
	snapshot.Snapshot,
	error,
) {
	return w.snapshot, nil
}

func (w World) Rows(
	_ context.Context,
	chatID string,
) (
	[]ledgerrow.Row,
	error,
) {
	return w.ledgers[chatID], nil
}

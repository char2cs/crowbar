package legacyworld

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/operation"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/ownership"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/core/home"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type World struct {
	chats      ownership.Chats
	operations operation.Source
	snapshot   snapshot.Snapshot
	records    interface {
		Projects(ctx context.Context) ([]legacy.Project, error)
		Workspaces(ctx context.Context) ([]legacy.Workspace, error)
		Repos(ctx context.Context) ([]legacy.Repository, error)
	}
	trees interface {
		Chats(ctx context.Context) (chats []tree.Chat, unread []string, err error)
		Nodes(ctx context.Context) ([]tree.Node, error)
		Folders(ctx context.Context) ([]tree.Folder, error)
	}
	ledgers map[string][]ledgerrow.Row
	closers []func() error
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

func (w World) Chats(
	ctx context.Context,
	h home.Home,
) (
	[]legacy.ChatRecord,
	error,
) {
	return w.chats.Chats(ctx, h)
}

func (w World) Operations(
	ctx context.Context,
	h home.Home,
) (
	[]operation.Operation,
	error,
) {
	return w.operations.Operations(ctx, h)
}

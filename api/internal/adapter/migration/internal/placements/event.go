package placements

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"

	"github.com/char2cs/asynx"
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/eventlog"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
)

const legacyTreeSchema = 1

type Event struct {
	chats eventlog.Log[chat.Doc]
	tree  eventlog.Log[node.Tree]
}

func NewEvent(
	chatLogPath string,
	treeLogPath string,
) Tree {
	return &Event{
		chats: eventlog.Log[chat.Doc]{Path: chatLogPath, Upcast: chat.KeepChatPlacement},
		tree:  eventlog.Log[node.Tree]{Path: treeLogPath, Upcast: keepTreeSchema},
	}
}

func (p *Event) Chats(
	ctx context.Context,
) (
	chats []chat.Chat,
	unread []string,
	err error,
) {
	err = p.chats.Replay(ctx, func(
		ctx context.Context,
		id string,
		ax asynx.Asynx[chat.Doc],
	) error {
		doc, getErr := ax.Get(ctx, id)
		if errors.Is(getErr, asynxModels.ErrNotFound) {
			return nil
		}
		if getErr != nil {
			slog.WarnContext(ctx, "migration: a chat's history does not replay", "chat_id", id, "err", getErr)
			unread = append(unread, id)
			return nil
		}
		chats = append(chats, chat.Chat{
			ID:        id,
			Workspace: doc.Workspace,
			Placement: node.Placement{ParentID: doc.ParentID, Order: doc.Order},
		})
		return nil
	})
	return chats, unread, err
}

func (p *Event) Nodes(
	ctx context.Context,
) (
	nodes []node.Node,
	err error,
) {
	trees, err := p.trees(ctx)
	if err != nil {
		return nil, err
	}
	for _, t := range trees {
		nodes = slices.AppendSeq(nodes, maps.Values(t.Nodes))
	}
	slices.SortFunc(nodes, compareNodes)
	return nodes, nil
}

func (p *Event) Folders(
	ctx context.Context,
) (
	folders []node.Folder,
	err error,
) {
	trees, err := p.trees(ctx)
	if err != nil {
		return nil, err
	}
	for _, t := range trees {
		folders = slices.AppendSeq(folders, maps.Values(t.Folders))
	}
	slices.SortFunc(folders, compareFolders)
	return folders, nil
}

func (p *Event) trees(
	ctx context.Context,
) (
	trees []node.Tree,
	err error,
) {
	err = p.tree.Replay(ctx, func(
		ctx context.Context,
		id string,
		ax asynx.Asynx[node.Tree],
	) error {
		t, getErr := ax.Get(ctx, id)
		if errors.Is(getErr, asynxModels.ErrNotFound) {
			return nil
		}
		if getErr != nil {
			return fmt.Errorf("migration: tree %s: %w", id, getErr)
		}
		trees = append(trees, t)
		return nil
	})
	return trees, err
}

func keepTreeSchema(
	builder *asynx.Builder[node.Tree],
) {
	builder.WithSchemaVersion(legacyTreeSchema)
}

func compareNodes(
	a node.Node,
	b node.Node,
) int {
	return cmp.Compare(a.ID, b.ID)
}

func compareFolders(
	a node.Folder,
	b node.Folder,
) int {
	return cmp.Compare(a.ID, b.ID)
}
